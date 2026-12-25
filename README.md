<h1 align="center"> crictty </h1>

<p align="center">
Beautiful, minimal TUI cricket scorecard viewer
</p>

<div align="center" style="width: 80%; margin: auto;">

<table>
  <tr>
    <th>1st Innings</th>
    <th>2nd Innings</th>
  </tr>
  <tr>
    <td><img src="assets/bat1.png" width="300"></td>
    <td><img src="assets/bat2.png" width="300"></td>
  </tr>
  <tr>
    <td><img src="assets/bowl1.png" width="300"></td>
    <td><img src="assets/bowl2.png" width="300"></td>
  </tr>
</table>

</div>

---

## Features

- **Live Cricket Scores:** Real-time updates from Cricbuzz
- **Match Details:** Team scores, current batsmen, bowler figures
- **Complete Scorecards:** Detailed batting and bowling statistics
- **Innings Navigation:** Browse through all innings with ease
- **Multi-Match Support:** Switch between multiple live matches
- **Vestaboard:** Show the selected match on your [Vestaboard](https://www.vestaboard.com)
- **Clean Interface:** Minimal, terminal-friendly design

## Installation

### Nix

```bash
nix profile install nixpkgs#crictty
```

### Docker

```bash
docker build -t crictty .
docker run --rm -it crictty
```

### `go install`

```bash
go install github.com/ashish0kumar/crictty@latest
```

### From Source

```bash
git clone https://github.com/ashish0kumar/crictty.git
cd crictty
go build
sudo mv crictty /usr/local/bin/
crictty -h
```

## Usage

```bash
# View all live matches
crictty

# View a specific match
crictty --match-id 118928

# Set refresh rate to 30 seconds
crictty --tick-rate 30000

# Show help
crictty --help
```

> [!TIP]
> To use the `--match-id` flag, open the specific match page on [Cricbuzz](https://www.cricbuzz.com), and extract the match ID from the URL <br>
`https://www.cricbuzz.com/live-cricket-scorecard/<id>/...`

### Controls

| Key | Action |
|-----|--------|
| **`←`** **`→`** | Switch between matches |
| **`↑`** **`↓`** | Navigate innings |
| **`b`** | Toggle batting/bowling view |
| **`q`** | Quit application |

## Vestaboard

crictty can keep a [Vestaboard](https://www.vestaboard.com) flagship up to date with the
match you have selected, for as long as it is running. Create a Cloud API token with write
permission ([instructions](https://docs.vestaboard.com/docs/read-write-api/authentication))
and put it in `~/.crictty.env`, or in `.env` in the directory you run crictty from:

```bash
VESTABOARD_API_KEY=your-token

# Optional
VESTABOARD_THEME=auto   # see below
VESTABOARD_OVERS=1      # update every this many overs
```

You can instead put the token alone in `~/.vestaboard_api_key`; it is used when no
`VESTABOARD_API_KEY` is set. Environment variables with the same names take precedence. Use `--vestaboard-off` to leave
the board alone for a session, or `--vestaboard` to make crictty exit with an error
if it cannot find an API key.

### When it updates

- Straight away for a wicket, a change of innings, a break in play, or a result
- At the end of every over, or every `VESTABOARD_OVERS` overs
- After 15 minutes without any of those, if the score has changed
- A few seconds after you switch to another match

News arrives at the `--tick-rate`, and updates are at least 16 seconds apart because
Vestaboard limits how often messages can be sent.

### What it shows

| Stage | Lines |
|-------|-------|
| Limited overs, batting first | Score, overs, run rate, projected score |
| Run chase, including the fourth innings of a Test | Score, runs needed, overs left, required run rate |
| Test, first innings | Score, overs, both batters |
| Test, second and third innings | Score, lead or trail, both batters |
| Finished | Both scores and the result |

### Themes

The theme sets the colours of the border. Set it with `VESTABOARD_THEME` or `--vestaboard-theme`:

| Theme | Border |
|-------|--------|
| `auto` | Colours of a team that is playing, or no border if neither has a theme |
| `none` | No border |
| A team, such as `"Brisbane Heat"` | That team's colours |
| Colours, such as `yellow,green` | One or two of red, orange, yellow, green, blue, violet, white, black |

Team colours, and which team wins when both have a theme, are listed in
[`theme.go`](internal/vestaboard/theme.go).

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Styling and layout
- [Cobra](https://github.com/spf13/cobra) - CLI framework

## Acknowledgments

- [Cricbuzz](https://www.cricbuzz.com) for providing cricket data
- [Charm](https://charm.sh/) for the excellent TUI libraries

## Contributing

Contributions are always welcome! Feel free to submit a Pull Request.

<br><br>

<p align="center">
	<img src="https://raw.githubusercontent.com/catppuccin/catppuccin/main/assets/footers/gray0_ctp_on_line.svg?sanitize=true" />
</p>

<p align="center">
        <i><code>&copy 2025-present <a href="https://github.com/ashish0kumar">Ashish Kumar</a></code></i>
</p>

<div align="center">
<a href="https://github.com/ashish0kumar/crictty/blob/main/LICENSE"><img src="https://img.shields.io/github/license/ashish0kumar/crictty?style=for-the-badge&color=CBA6F7&logoColor=cdd6f4&labelColor=302D41" alt="LICENSE"></a>&nbsp;&nbsp;
</div>
