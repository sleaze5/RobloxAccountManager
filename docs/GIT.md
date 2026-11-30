# Git

This file gives the rules for commits, pull requests, issues, and merging. Write every commit message, pull request, and issue as [WRITING.md](./WRITING.md) describes, with the terms of its [glossary](./WRITING.md#glossary). [RELEASE.md](./RELEASE.md) says what a push to `main` starts.

## Commits

- Use only the configured Git identity of the author. Never add AI co-authors, attribution, trailers, or signatures.
- Write a commit message as one line, with no body.
- Write the message as one short sentence in [sentence case](./WRITING.md#capitalization), without a final period. Start it with a verb in the imperative, such as "Rename groups in the UI". Match the style of earlier commits.
- Name what changed for the user, not the files that changed.

## Pull requests and issues

- Write the title like a commit message.
- Keep the description to a short list of the changes and the reasons.
- End the first description with this line. Replace `{model_slug}` with the slug of the current model and `{harness}` with the harness that runs it:

    ```markdown
    This was written by `{model_slug}` in `{harness}` on behalf of the author.
    ```

- When you edit the description of a pull request or issue during a review, keep the text of the author unchanged and add this line at the end:

    ```markdown
    This was also edited by `{model_slug}` in `{harness}`.
    ```

- Never add chat session links, such as `claude.ai/code/session_...` or `chatgpt.com/c/...`, to titles, descriptions, or comments.
- Add AI attribution only with the two lines above. Never add it to commits, code comments, documents, or later messages.

## Merging

- Before you merge, update the pull request branch with `main`.
- Merge with Squash and merge, so that all commits become one. Never use a merge commit or rebase and merge.

## Git checklist

- [ ] Each commit uses the configured identity of the author and has no AI attribution.
- [ ] Each commit message and title is one line in sentence case that starts with an imperative verb and names what changed for the user.
- [ ] The pull request description is a short list of the changes and the reasons, and its first version ends with the disclosure line.
- [ ] No title, description, or comment has a chat session link.
- [ ] The branch is up to date with `main` before Squash and merge.
- [ ] Each text passes the [Writing checklist](./WRITING.md#writing-checklist).
