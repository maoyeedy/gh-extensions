# gh-repos

- `domain` owns `RepoRow`, `RootEntry`, and `RepoDetail`; `githubapi.Service` is read-only (no delete or archive endpoints), paginates `GET user/repos?affiliation=owner&sort=pushed&direction=desc&per_page=100` via `ghapi.ParseNextLink`, and treats HTTP 404 on `/readme` and `/contents` as empty state.
- `app.RepoService` owns `is:*` and `lang:*` filter token parsing; `f` cycles `all` -> `public` -> `private` -> `fork` -> `archived` (index 1 must stay `public` because `scripts/readme-shots.sh` sends `fss`).
- List rows show title plus flush-right `EffectiveVisibility()` (`minListVisWidth = 34`); `fork` and `archived` badges render on the right-pane metadata line.
- Preview is one scroll: root file tree first, then `README.md \u2500\u2500\u2500` (`tuikit.RenderSectionRule`) and `highlight.Code` output soft-wrapped to the pane width, with a `> 1 MB` truncation banner as a body line under the README rule.
- `p` opens a read-only repo-details modal (`modalRepoDetail`, `modalKind` alongside `modalHelp`) from either pane, rendered straight from the loaded `RepoRow` (URL, forks, issues, default branch, topics, homepage, created/updated ages); `p`/`esc` close it and the body clamps by terminal height like the help overlay.
- Right-pane header keeps 4 fixed rows (title, horizontal rule, metadata with flush-right scroll pos, fixed description reserving `(no description)` when empty) so `previewBodyHeight()` matches `renderPreviewPane()` without body jump; `filter:` and `search:` chips stay in the top header so `Repos (N)` + `sort:` stays visible.
- Star contrast tiers: `0` uses `stylePaneSubtitle`, `1-9` uses `styleRepoStars`, `>=10` uses `styleRepoStarsHigh`.
