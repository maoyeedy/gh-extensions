# TUI Guide

Applies when working in `internal/tui`.

## Code Review Checklist

- [ ] New TUI key binding? `keys.go` -> `model.handleKey` -> help overlay -> test
- [ ] New modal? Constructor owns title + subject-naming body -> hint pairs in `modal_view.go` `view()` (esc last) -> content-capped by `renderModalBox`
- [ ] New cycled iota? Add the `<Prefix>End` sentinel and cycle with `% int(<Prefix>End)`; identity tags need none
- [ ] Virtual list guards? Mutating actions checked through `canMutate(list)`
- [ ] Cache invalidation? Invalidates via `svc.(interface{ Invalidate() })`; never calls GraphQL directly
- [ ] Shared API/formatting helpers extracted to `githubapi`/`humanize` before duplicating across packages?

## Pitfalls & Conventions

- `internal/tui` owns its lipgloss rendering. Use `RepoRow`/`ListRow` from `internal/domain`.
- Layout: `calcPaneGeometry` owns pane widths, the 3-cell `" \u2502 "` separator gutter (`detailStartX`), and the narrow single-pane breakpoint. Repo rows are name-first: stars/language show only while the name column keeps its `repoMinNameWithUX` (30) budget and hide before names clip below it -- stars appear from terminal width ~66.
- Viewport height: `listPaneH()` and `repoPaneH()` must match the exact header, title, and rule/search-bar rows subtracted by the renderers (`headingRows = 4` -- search replaces the rule row in-place so rows never shift) so scroll offsets never drift.
- Star count contrast tiers: `<100` uses `stylePaneSubtitle` (faint), `100-999` uses `styleRepoStars` (yellow `3`), and `>=1000` uses `styleRepoStarsHigh` (bold yellow `3`).
- Virtual lists: only `Unlisted` is virtual. Mark with `StarList.IsVirtual`, guard list mutations through `canMutate(list)`, and load repos through the existing repo-cache path using `app.StarListService.ListUnlistedRepos`. Do not add `All Starred`.
- Topics: TUI fetches topics only for preview or topic-dependent paths.
- Search buffer: hoist `tokenCache` map + `editPrev`/`editCurr` `[]int` outside the repo loop; reuse via `growIntSlice`.
- Sentinel `iota`: a block that is cycled with `% int(<Prefix>End)` (as `sort.go` does) ends with `<Prefix>End`. Identity tags such as `modalKind` or `paneList` are never cycled, so they carry no sentinel.
