# gh-extensions

My GitHub CLI (`gh`) extensions for browsing and pruning large collections of my gists, repos and stars from the terminal. Shared as-is; MIT licensed (see [LICENSE](LICENSE)).

## Extensions

| Extension | What it does | Install |
|---|---|---|
| [gh-gists](gh-gists/README.md) | Browse, search, preview, edit, and delete gists | `gh extension install maoyeedy/gh-gists` |
| [gh-repos](gh-repos/README.md) | Browse, filter, sort, and preview repositories | `gh extension install maoyeedy/gh-repos` |
| [gh-stars](gh-stars/README.md) | Browse, search, sort, and prune GitHub Star Lists | `gh extension install maoyeedy/gh-stars` |

Each one opens a list on the left and a preview on the right; see its README for keys.

## Screenshot layout variants (pick one)

### A. Markdown table, name above image

| gh gists | gh repos | gh stars |
|---|---|---|
| [![gh gists](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-gists/assets/screenshot.png)](gh-gists/README.md) | [![gh repos](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-repos/assets/screenshot.png)](gh-repos/README.md) | [![gh stars](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-stars/assets/screenshot.png)](gh-stars/README.md) |

### B. Inline images, one row, equal width

<p>
  <a href="gh-gists/README.md"><img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-gists/assets/screenshot.png" alt="gh gists" width="32%"></a>
  <a href="gh-repos/README.md"><img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-repos/assets/screenshot.png" alt="gh repos" width="32%"></a>
  <a href="gh-stars/README.md"><img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-stars/assets/screenshot.png" alt="gh stars" width="32%"></a>
</p>

### C. HTML table, caption under each image

<table>
  <tr>
    <td align="center" width="33%"><a href="gh-gists/README.md"><img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-gists/assets/screenshot.png" alt="gh gists"></a><br><code>gh gists</code></td>
    <td align="center" width="33%"><a href="gh-repos/README.md"><img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-repos/assets/screenshot.png" alt="gh repos"></a><br><code>gh repos</code></td>
    <td align="center" width="33%"><a href="gh-stars/README.md"><img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-stars/assets/screenshot.png" alt="gh stars"></a><br><code>gh stars</code></td>
  </tr>
</table>

### D. Collapsible, one full-width image per extension

<details>
<summary><code>gh gists</code></summary>

![gh gists](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-gists/assets/screenshot.png)

</details>

<details>
<summary><code>gh repos</code></summary>

![gh repos](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-repos/assets/screenshot.png)

</details>

<details>
<summary><code>gh stars</code></summary>

![gh stars](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-stars/assets/screenshot.png)

</details>

### E. Screenshot column inside the Extensions table

| Extension | Screenshot |
|---|---|
| [gh-gists](gh-gists/README.md) | <img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-gists/assets/screenshot.png" alt="gh gists" width="360"> |
| [gh-repos](gh-repos/README.md) | <img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-repos/assets/screenshot.png" alt="gh repos" width="360"> |
| [gh-stars](gh-stars/README.md) | <img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-stars/assets/screenshot.png" alt="gh stars" width="360"> |

## Requirements

- Install [GitHub CLI](https://cli.github.com) and log in with `gh auth login`; the extensions use that login and store no tokens. `gh auth status` shows which account they will read.
- They are full-screen terminal UIs (TUIs): run them in an interactive terminal. They take no arguments and do not work in scripts or pipes.
