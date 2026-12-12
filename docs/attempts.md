# Attempts and debriefs

A private copy lets you edit freely and return to a clean starting point. From a committed checkout, run the following in the repository root. Use a private, backed-up parent directory. In a temporary workspace, export the private folder before deleting the workspace.

```sh
id=001-last-collection
attempt="../engineering-labs-private/$id/attempts/$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$attempt"
git rev-parse HEAD > "$attempt/revision"
git archive HEAD "exercises/$id/" docs/attempts.md templates/learning-record.md | tar -x -C "$attempt"
cp templates/learning-record.md "$attempt/notes.md"
cd "$attempt/exercises/$id"
make start
```

Skip the copy of `notes.md` if you prefer. Keep the edited source, relevant evidence and any notes in that attempt directory. It has no connection to the original Git history. Keep any version control for attempts private and independent. Never push answers to the starting repository, even on another branch.

For lab 001, stop the previous copy first. All copies use the same default Compose project. Use `make reset` to replace the data before a new attempt. For simultaneous copies choose distinct `COMPOSE_PROJECT_NAME` and `LAB_PORT` values **before** starting each copy and keep them exported for its entire lifecycle.

For a clean repeat, create a fresh timestamped directory. To use a past edition, substitute the saved revision for `HEAD` in both Git commands. A database reset never undoes source edits. After several attempts compare your notes for repeated assumptions, missing evidence and subjects to practise. Share only the learning goals you want a future author to use.

## When you want help

Private packs follow `engineering-labs-private/<id>/instructor/<edition>/` beside the repository. Match the ID and edition in the brief. If you received a ZIP, extract it **outside** the checkout. Start with `HINT-1.md` and open later hints individually. Save `GUIDE.md` and the reference files for the debrief. The catalog never depends on these files.
