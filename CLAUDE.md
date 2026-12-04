# Claude session entry point

Use the shared project instructions and the current checkpoint below. On “resume” or “continue”, pick up the interrupted work from **Resume here** in TODO.md. Check the branch and existing outputs before repeating a step. Update that same checkpoint with the verified result and the next action before handing the session over.

## Working in this checkout with Claude Code

These notes cover the tools of a Claude Code session. The rules for the code itself are in the section “Write and change code” of the shared instructions.

- **Write files with the Edit and Write tools.** A Python script passed through a heredoc in the Bash tool loses one level of backslash escaping here: an escaped `\\n` reaches the file as a line break, and a Windows path such as `C:\ffmpeg\bin` as a form feed and a backspace. That has broken a test file and a recorded path in past sessions. Use a heredoc only for text with no backslash in it.
- **Time one thing at a time.** A benchmark taken while another command of the same session is still running is not a measurement. One such reading suggested a 1.8-fold gain that five clean repetitions showed to be nothing.
- **When the owner asks for subagents**, give each one an explicit model, the files it owns, the instruction to fix nothing outside them, and the commands that decide whether it is done. Use the smallest model that fits: a small one for mechanical sweeps, a middle one for a specified implementation or prose, the largest for numerical or statistical correctness. Without that request, do the work in the main session.
- **Put what only the owner can decide in [WAITING.md](WAITING.md)**, and when you offer the owner a choice, say that it is listed there. Open it at the start of a session, because some of its items are what the rest of the work is waiting for.
- **Findings come from `tools/findings.py`**, which reads the cards for the clickbytes index; see AGENTS.md. Never hand-write a findings file or set a novelty the records do not state.
- **Cross-project findings are separate.** For the approved five-project programme, follow the contract and schema linked from AGENTS.md. Keep `clickbytes-findings/1` unchanged; generate LIFE's report and combined index with their `tools/cross_project_*.py` scripts.
- **Run the identity guard** from the shared instructions before a commit or a push, and push only when the owner has asked for that push.
- **Reply to the owner in Polish, in plain words.** Repository documents, code comments and commit messages stay in English.

@AGENTS.md
@TODO.md

- Work may be split among models of different capability; the roles and rules are in [AGENTS.md](AGENTS.md#dividing-work-among-models).
