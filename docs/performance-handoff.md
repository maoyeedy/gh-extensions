# Performance Handoff: Techniques from ccr Go Port

District from a session-picker CLI port (ccr) that achieved 2.4-3.3ms warm scan
on 300 files (2x faster than the equivalent Rust port). Many techniques apply
directly to gh-extensions list browsers. This doc is a handoff -- not a design.
Pick what fits.

---

## 0. Static Binaries: CGO_ENABLED=0

Set `CGO_ENABLED=0` for release builds. Produces fully static binaries with
zero shared library dependencies -- runs on any Linux distro (glibc, musl,
NixOS) without modification.

```bash
CGO_ENABLED=0 go build -o ccr ./cmd/ccr
```

Scope it to the build script, not globally -- a user-level `CGO_ENABLED=0`
breaks `go test -race` (needs cgo for the race detector) and any cgo
dependencies. gh-extensions `scripts/build.sh` already does this correctly.

---

## 1. Measurement First

Always profile before optimizing. Go's built-in tools are sufficient:

```bash
go test -bench=. -benchmem -run=NONE ./internal/...
go test -cpuprofile=cpu.prof -bench=. ./internal/...
go tool pprof cpu.prof
```

Key metrics: **B/op** and **allocs/op** are deterministic. **ns/op** varies
wildly on Windows (Defender real-time protection taxes every file open at
~11-27us and serializes them). Trust B/op and allocs/op over ns/op.

---

## 2. Allocation Reduction Techniques

### 2a. Exact-sized buffers, no Sprintf

WriteSessions went from 2,420 allocs to 14 by formatting into one
pre-allocated buffer instead of using `fmt.Sprintf` per row:

```go
// Bad: Sprintf allocates per call
for _, row := range rows {
    buf.WriteString(fmt.Sprintf("%s\t%s\t%d\n", row.Tag, row.Title, row.Age))
}

// Good: pre-allocate, write directly
buf := make([]byte, 0, estimatedSize)
for _, row := range rows {
    buf = append(buf, row.Tag...)
    buf = append(buf, '\t')
    buf = append(buf, row.Title...)
    // ... etc
}
```

### 2b. sync.Pool vs channel free-lists

`sync.Pool` is cleared every GC cycle. For high-frequency allocations that
must survive GC, use a channel-based free-list:

```go
// Channel free-list: GC-surviving, zero-alloc steal
type freeList struct {
    ch chan []byte
}

func newFreeList(capacity int, itemSize int) *freeList {
    fl := &freeList{ch: make(chan []byte, capacity)}
    for i := 0; i < capacity; i++ {
        fl.ch <- make([]byte, 0, itemSize)
    }
    return fl
}

func (fl *freeList) Get() []byte {
    select {
    case b := <-fl.ch:
        return b[:0]
    default:
        return make([]byte, 0, cap(<-fl.ch))
    }
}

func (fl *freeList) Put(b []byte) {
    select {
    case fl.ch <- b[:0]:
    default: // full, let GC handle it
    }
}
```

Caveat: for some workloads `sync.Pool` still wins (~20% in our FormatRow
benchmark). Measure both.

### 2c. Substring parsing, no strings.Split

TSV/cache parsing with `strings.Split` allocates a slice + substrings per
line. Hand-rolled field extraction is zero-alloc:

```go
// Bad: allocates []string + N substrings per line
fields := strings.Split(line, "\t")

// Good: find tab positions, slice in-place
func parseFields(line string) [8]string {
    var fields [8]string
    start := 0
    for i := 0; i < 8; i++ {
        end := strings.IndexByte(line[start:], '\t')
        if end < 0 {
            fields[i] = line[start:]
            break
        }
        fields[i] = line[start : start+end]
        start += end + 1
    }
    return fields
}
```

### 2d. Hand-rolled int parsers

`strconv.Atoi` allocates. For known-format integers (ages, counts), a
hand-rolled parser is zero-alloc:

```go
func parseInt(s string) int {
    n := 0
    for _, c := range s {
        if c < '0' || c > '9' {
            break
        }
        n = n*10 + int(c-'0')
    }
    return n
}
```

Verified exact vs `strconv` over 200k inputs in our test suite.

### 2e. Zero-alloc path comparison

`IsPathUnder` went from 139ns to 35ns by avoiding `strings.ToLower` and
`strings.ReplaceAll` allocations. Compare byte-by-byte with ASCII case
folding on the fly:

```go
// Bad: allocates lowered copy + replaced copy
func isPathUnderBad(path, root string) bool {
    p := strings.ToLower(strings.ReplaceAll(path, "/", "\\"))
    r := strings.ToLower(strings.ReplaceAll(root, "/", "\\"))
    return strings.HasPrefix(p, r)
}

// Good: zero-alloc, fold case and separators inline
func isPathUnderGood(path, root string) bool {
    // ... byte-by-byte comparison with inline case folding
    // and '/' -> '\\' normalization
}
```

---

## 3. File I/O Optimization (Windows)

### 3a. Raw Win32 over os.Open

`os.Open` + `io.ReadAll` goes through multiple layers: `*os.File`,
`poll.FD`, finalizers, UTF-16 conversion. Raw Win32 skips all of it:

```go
//go:build windows

func readFileRaw(path string) ([]byte, error) {
    pathUTF16, _ := windows.UTF16PtrFromString(path)
    handle, err := windows.CreateFile(
        pathUTF16,
        windows.GENERIC_READ,
        windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
        nil,
        windows.OPEN_EXISTING,
        windows.FILE_ATTRIBUTE_NORMAL,
        0,
    )
    if err != nil {
        return nil, err
    }
    defer windows.CloseHandle(handle)

    var size uint32
    windows.GetFileSizeEx(handle, &size)
    buf := make([]byte, size)
    var read uint32
    windows.ReadFile(handle, buf, &read, nil)
    return buf[:read], nil
}
```

Build-tagged with a portable `os.ReadFile` fallback for Unix.

### 3b. Short read = EOF

After a `ReadFile` that returns fewer bytes than requested, the file is at
EOF. Skip the zero-byte confirmation read:

```go
// Bad: always does a second read to confirm EOF
n, _ := read(handle, buf)
n2, _ := read(handle, buf2) // returns 0, wasted syscall

// Good: short read means EOF
if n < len(buf) {
    return buf[:n] // done, no second read
}
```

Saves ~11us per small file on Windows (one less AV-scanned syscall).

### 3c. Worker pool sizing: 8 > 32 on Windows

Windows Defender real-time protection **serializes** file opens. More
threads = more contention = slower. We measured:

| Workers | Warm scan (300 files) |
|---|---|
| 4 | ~3.5ms |
| 8 | **~2.4ms** |
| 16 | ~2.8ms |
| 32 | ~3.3ms |

Use a persistent pool capped at 8, not a spawn-per-call goroutine storm.
Allow override via env var (`CCR_THREADS=16`).

### 3d. Parallel subdir enumeration

For directory walks with >4 subdirs, enumerate subdirs in parallel. Single
biggest win in our walk optimization (1.3ms -> 0.39ms).

---

## 4. TUI Caveats (Bubble Tea v2 / Lip Gloss v2)

### 4a. cell.TextWidth does NOT strip ANSI codes

This was a bug that cost us a debugging session. `cell.TextWidth` counts
every byte including ANSI escape sequences:

```go
// BUG: measures styled string, counts ANSI bytes as cells
styled := lipgloss.NewStyle().Foreground(red).Render("hello")
w := cell.TextWidth(styled) // WRONG: includes \x1b[...m bytes

// FIX: measure BEFORE styling
raw := "hello"
w := cell.TextWidth(raw) // correct: 5 cells
styled := lipgloss.NewStyle().Foreground(red).Render(raw)

// OR: use lipgloss.Width() which strips ANSI
w := lipgloss.Width(styled) // correct
```

Rule: **measure raw strings with `cell.TextWidth`, measure styled strings
with `lipgloss.Width()`.**

### 4b. Bubble Tea v2 import path

```go
// v2 uses charm.land, not github.com/charmbracelet
import tea "charm.land/bubbletea/v2"
import "charm.land/lipgloss/v2"
```

### 4c. AltScreen is a View field, not a ProgramOption

```go
// v2: set on every View() return
func (m model) View() tea.View {
    v := tea.NewView(m.render())
    v.AltScreen = true // NOT tea.WithAltScreen()
    return v
}
```

### 4d. lipgloss.Color is a function, not a type

```go
// v2: lipgloss.Color("red") returns a color.Color
// For struct fields, use color.Color from image/color:
import "image/color"

type Palette struct {
    Tag color.Color // NOT lipgloss.Color
}
```

### 4e. Background color auto-detection

```go
func (m model) Init() tea.Cmd {
    return tea.RequestBackgroundColor
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.BackgroundColorMsg:
        if msg.IsDark() {
            m.palette = Mocha()
        } else {
            m.palette = Latte()
        }
    }
    return m, nil
}
```

Terminals that don't support the query simply never reply -- default to
Mocha and let the user override with `--latte`.

### 4f. j/k in live-filter interfaces

When typing filters the list live, `j`/`k` must insert into the search
query, not navigate. Navigation is arrow-keys only. This is a deliberate
choice -- vim-style navigation conflicts with text entry.

### 4g. Alternate screen, not inline viewport

Inline viewport (fzf --height style) was attempted in the Rust port and
abandoned: `Viewport::Inline` returns viewport-relative coordinates, making
cursor cleanup after exit impossible across terminal emulators. Always use
the alternate screen for full-screen TUIs.

---

## 5. Scanner / Parser Techniques

### 5a. Single-pass multi-needle scanning

Instead of running N separate searches per chunk, do one left-to-right pass
with per-candidate needle dispatch:

```go
// Bad: 4 separate bytes.Index calls per chunk
idx1 := bytes.Index(chunk, needle1)
idx2 := bytes.Index(chunk, needle2)
idx3 := bytes.Index(chunk, needle3)
idx4 := bytes.Index(chunk, needle4)

// Good: one pass, dispatch on first byte
for i := 0; i < len(chunk); i++ {
    switch chunk[i] {
    case '"':
        // handle quote, skip escaped chars
    case 'c':
        if matchNeedle(chunk[i:], needleCustomTitle) { ... }
    case 'a':
        if matchNeedle(chunk[i:], needleAiTitle) { ... }
    // ... etc
    }
}
```

62-272x faster on padding chunks in our benchmarks.

### 5b. Fused SIMD quote-filter (advanced)

For JSONL scanning, a SIMD pass that filters to quote positions first,
then dispatches needles only on candidates:

```
Chunk: [...."customTitle":"foo"...."aiTitle":"bar"....]
         ^             ^                  ^
SIMD: find all '"' positions in one pass
Then: check what follows each quote position
```

The Zig port used `@Vector` for this. Go can use `encoding/binary` or
manual byte scanning -- the principle is the same: filter first, dispatch
second.

---

## 6. What Didn't Help (Measured and Rejected)

Document these so the next person doesn't waste time:

| Technique | Result |
|---|---|
| GOAMD64=v3 | Inconclusive amid noise; scan is syscall-bound |
| PGO (Profile-Guided Optimization) | No measurable win |
| mmap for file reading | Rejected by analysis; ReadFile is faster for small files |
| Aho-Corasick / Boyer-Moore-Horspool | Single-pass dispatch was faster |
| Stack-backed buffers for path formatting | Escape analysis forces heap anyway |
| 32 worker threads | Slower than 8 (Defender serializes opens) |
| `-Dcpu=native` (Zig) | Inconclusive amid noise |

---

## 7. Delete Safety Rules (if implementing file deletion)

From the ccr Rust port's hard-won lessons:

1. **Canonicalize the parent folder, not the file.** Canonicalizing a
   missing file fails on Windows and the raw-path fallback never matches
   the canonical store root.
2. **Refuse empty SIDs.** `strings.HasPrefix(path, "")` matches every file
   and would wipe the entire folder.
3. **Refuse non-expected extensions.** Only delete `.jsonl` files, never
   arbitrary paths from user input.
4. **Use `y` to confirm, `n`/`esc` to cancel.** Never `enter` for
   destructive actions.

---

## Summary: What to Steal for gh-extensions

| Technique | Applicability to gh-extensions |
|---|---|
| Exact-sized buffers, no Sprintf | High -- list row formatting |
| Substring parsing, no strings.Split | High -- cache/API response parsing |
| Hand-rolled int parsers | Medium -- count/age display |
| Zero-alloc path comparison | Low -- less file path work |
| cell.TextWidth ANSI caveat | **Critical** -- affects all TUI rendering |
| Bubble Tea v2 API caveats | **Critical** -- affects all TUI code |
| Background color detection | High -- better default theming |
| Raw Win32 file I/O | Low -- API-bound, not file-bound |
| Worker pool sizing | Medium -- API pagination concurrency |
| Single-pass multi-needle | Low -- JSON API responses, not JSONL files |
| sync.Pool vs channel free-lists | Medium -- high-frequency allocations |
| Delete safety rules | High -- gh-gists/gh-stars have delete |
