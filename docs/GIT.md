# Git

This file gives the rules for commits, branches, pull requests, issues, and merging. Write every commit message, pull request, and issue as [WRITING.md](./WRITING.md) describes, with the terms of its [glossary](./WRITING.md#glossary). [CI_CD.md](./CI_CD.md) says what a push to `main` starts.

## Commits

- Use only the configured Git identity of the author. Never add AI co-authors, attribution, trailers, or signatures.
- Commit as you work, not once at the end. Commit each logical unit as soon as it is complete, before you start the next.
- Make each commit one small, cohesive unit, such as one phase or scope of a feature. Group related edits, and do not commit each file or edit alone.
- Write a commit message as one line, with no body.
- Write the message as one short sentence in [sentence case](./WRITING.md#capitalization), without a final period. Start it with a verb in the imperative, such as "Rename groups in the UI". Match the style of earlier commits.
- Name what changed for the user, not the files that changed.

## Branches

- Commit each change to your branch.
- Ask the user before you push a new branch for the first time. After that, push every commit without asking, so that the local and remote branches stay in sync.

## Pull requests and issues

- Do not open a pull request until the user confirms it. When the changes take shape and look ready, ask the user once whether they want one.
- Write the title like a commit message.
- Write the description as a short, direct summary of what changed and why. Do not list every change.
- After each commit or series of commits that you push, check whether the title and description still match the pull request. If they do not, update them, and keep them short. Do this every time.
- Keep the text of other authors, unless your commits make it wrong.

### Attribution

End the description of each pull request and issue with one line that names every agent that opened or edited it:

```markdown
Worked on by: `{model_slug}` (`{harness}`), `{model_slug}` (`{harness}`)
```

- Replace `{model_slug}` with the slug of the model and `{harness}` with the harness that runs it. If you may not name the exact slug or harness, write the most exact name that you may give, such as `Claude`.
- When you open a pull request or issue, write the line with your model and harness.
- When you edit one, add your model and harness to the end of the line. If the line already names the same model and harness, such as from another thread, do not add it again.
- Add AI attribution only with this line. Never add it to commits, code comments, documents, or the comments of a pull request or issue, unless your harness requires it, such as a footer.
- Never add chat session links, such as `claude.ai/code/session_...` or `chatgpt.com/c/...`, to titles, descriptions, or comments.

## Merging

- Before you merge, update the pull request branch with `main`.
- Merge with Squash and merge, so that all commits become one. Never use a merge commit or rebase and merge.

## Git checklist

- [ ] Each commit uses the configured identity of the author and has no AI attribution.
- [ ] Each commit is one small, cohesive unit of work, committed as soon as it was complete.
- [ ] Each commit message and title is one line in sentence case that starts with an imperative verb and names what changed for the user.
- [ ] The user confirmed the first push of the branch and its first pull request. Every later commit is pushed.
- [ ] The title and description match the latest commits, and the description says shortly and directly what changed and why.
- [ ] The description ends with one "Worked on by" line that names each model and harness once.
- [ ] You added no chat session link, and no AI attribution other than the "Worked on by" line or a footer that your harness requires.
- [ ] The branch is up to date with `main` before Squash and merge.
- [ ] Each text passes the [Writing checklist](./WRITING.md#writing-checklist).
