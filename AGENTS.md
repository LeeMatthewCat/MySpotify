# AGENTS.md

## Tests

Only write a test for behaviour that can actually break. If the code under test could change without the test noticing, or the test would fail on a harmless rewording, don't write it.

**Write tests for:**

- What input does: clicks, keys, drags, gestures and scrolling, and the state or effect they lead to (seeking when the progress bar is let go, Space after opening Now Playing, back and forward, flinging the cover, liking a song, leaving a radio).
- Logic that doesn't need a view: parsing lyrics, formatting times and counts, the player's queue, seeking, fading and cache, decoding streams and images.
- A regression you just fixed. Say in the test's comment what went wrong.
- Frame budgets, in `perf_test.go`, so idle views don't start asking for frames they don't need.

**Don't write tests that:**

- Check that a list of labels shows on screen. That repeats the view code and breaks whenever the wording changes.
- Check default settings or the order of rows in a form.
- Test MyGo itself, for example that `AnimateTo` or a spring moves from 0 to 1.
- Depend on the wall clock. `ui.NewTester` starts its clock at the current time, so anything with a phase taken from the clock passes or fails depending on when the test runs. Also, `FramePending` ignores frames waiting on `After` or `Painter.After`.

**How:**

- Build views with `ui.NewTester` and set up the app with `newTestApp` (in `internal/app/helpers_test.go`). Find elements by their accessibility label, then `Click`, `RightClick`, `Press`/`Move`/`Release` or `Key`, and check the app's state afterwards.
- Swap out the network and the clipboard through package variables such as `likeSong` and `copyText`, and restore the real one with `defer`.
- Live tests that call Spotify skip unless `LIVE` is set.
- Look at visuals instead of asserting on them. The `NM_FRAMES` tests save PNGs into that directory and skip when it isn't set. Check pixels only for coverage, such as whether a layer still covers the window.
- Start each test with a one-sentence comment saying the behaviour it checks, in the style of the code.
- Run `go test ./internal/...` before committing, and run a new UI test with `-count=5`. Fix or delete a flaky test; don't retry it.

## Agent skills

### Issue tracker

本專案使用 GitHub Issues 追蹤任務與決策，預設鎖定個人 Fork 儲存庫 `LeeMatthewCat/MySpotify`。詳見 `docs/agents/issue-tracker.md`。

### Triage labels

採用五個標準分流標籤（`needs-triage`、`needs-info`、`ready-for-agent`、`ready-for-human`、`wontfix`）。詳見 `docs/agents/triage-labels.md`。

### Domain docs

採用單一上下文架構（專案根目錄 `GLOSSARY.md` 與 `docs/adr/`）。詳見 `docs/agents/domain.md`。

### Fork 同步與 README 維護

- 個人 Fork（`LeeMatthewCat/MySpotify`）的所有 `README*.md`（`README.md`、`README.zh-CN.md`、`README.zh-TW.md`、`README.ja.md`、`README.it.md`）禁止加入二進位／執行檔下載連結或 `releases/latest` 下載徽章（依 GitHub Support 規範，以避免觸發帳號風控）；同步 `upstream/main` 若遇 `README*.md` 衝突，保留移除下載連結的版本。
- 向上游 `margbug01/MySpotify` 發 PR 時，另開乾淨分支並只挑選功能性 commits，不要包含移除 README 下載連結的 commit（`059eacd`）以及本機工作區文件（`AGENTS.md`、`GLOSSARY.md`、`docs/adr/`、`docs/agents/`）。
