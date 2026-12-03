# Uploads: `--file` on generated commands and `--form` on `wink api` (design)

Status: approved. Part 2c of #14. Size: a small project (one shared builder, two callers).

## Why

Ten operations are multipart uploads (nine `upload-media`-style commands that take a list `files`, and `extranet general-manager upload-profile-picture`, which takes one `file`). They are the only operations `wink` still refuses, and the refusal sends people to a hand-built form for `wink api --input`. `wink api -F name=@file` cannot help: it reads a file's text into a JSON field. After this, an upload is one command, and `wink api` can send a form too.

## Approaches

- **A. `--file PATH` on the generated commands, body built in memory.** Smallest change: the request type already carries a byte slice and the retry, dry-run and trace code rely on that.
- **B. `--form name=@file` on `wink api`**, using the same builder. Chosen together with A (decision of the user).
- **C. Stream the files.** Rejected: it changes the request type, retries (a stream cannot be replayed), dry run and trace, and nothing in the specs suggests uploads that large.

Picked: A and B.

## Design

**One builder**, package `internal/form`: `Build(parts []Part, max int64) (body []byte, contentType string, err error)`. A `Part` is a text part (name, value) or a file part (name, path). Nothing is sent and no part is built until every file is read and checked.

- A missing, unreadable, empty or non-regular file (a directory, a device), a file name with a control character, or a total over the cap is exit 2 naming the option and the file as typed. A message never quotes file content.
- The cap is **64 MiB** of files in all; text parts and the framing are not counted (my call: it guards memory, the platform's own limit still applies and its refusal is shown as usual).
- The file name sent is the base name only, so no local path leaves the machine.
- The content type of a file part comes from its extension, else from sniffing its first 512 bytes, else `application/octet-stream`.
- The boundary is random per build; the `Content-Type` header carries it. The same file given twice is sent twice.

**Generated commands.** The generator reads the multipart schema: exactly one property, binary (`format: binary`) or a list of binary. Anything else (a text part, two parts, another media type) fails the generation, so a future spec change is noticed instead of misread. The table records the part name and whether it is a list (`Upload` stops being a bool). The command gets `--file PATH`, repeatable for a list and given once for a single file; at least one is required (exit 2 otherwise, before anything is sent, naming `--file`). `--data` and the field options do not exist on these commands. `unsupported`, `refusal` and the generated "wink api" hint for uploads go away.

**`wink api`.** `--form name=@path` (a file part) and `--form name=text` (a text part), repeatable, in the order given. `--form` makes the method POST unless `-X` says otherwise, and sets the content type itself. It cannot be combined with `-f`, `-F`, `--input` or a `Content-Type` header (exit 2, nothing sent). A text part holds text as given (no `@@` escape; a value that must start with `@` is not supported: my call, YAGNI). `@-` (stdin) is not supported for a file part, since a part needs a name.

**Checks and output.**
- Everything is checked before the confirmation, the account lookup and any send, also under `--dry-run`.
- A dry run shows the request with a body of the form `{"multipart": [{"name": "files", "filename": "a.jpg", "type": "image/jpeg", "size": 1234}, ...]}`; never content. The trace shows no body, as before.
- Upload commands are not "destructive": no prompt. They get the usual transcript line (they are POSTs).
- A secret never appears: file content and local paths are not echoed in messages beyond the path the person typed in a refusal about that very file.

## Goals, non-goals, anti-goals

- Goals: all 10 operations send a correct multipart body; `wink api` can send files; every refusal is exit 2 with nothing sent.
- Non-goals: streaming, stdin as a file, a content-type override, a file count limit, checking that a file is an image, an `@@` escape.
- Anti-goal: reading a large file twice, or sending half an upload because a later file was bad.

## Left to the builder

Names of helpers, the exact wording of messages (they name option and file, never content), how `dryBody` learns that a body is multipart (a field on `api.Request` or on `callMeta`), the golden for the generator fixture.

## Tests (public repo: fakes only, no real host or keychain)

- `internal/form`: parts in order, boundary and header, file name is the base name, content types (extension, sniffed, fallback), refusals (missing, directory, empty, control character in a name, over the cap), a text part, the same file twice.
- Generator: single and list schema, a text part and a second part fail, the golden table.
- Commands, over a fake server: `--file` once and repeated, none given (exit 2), a bad file sends nothing, dry run shows the parts and no content, `--data` does not exist on these commands, the whole table (every upload operation sends a body its schema accepts).
- `wink api`: `--form` with a file and text, method defaults to POST, combinations refused.
- `TestCommittedCounts` pins the number of upload operations (10) and of list ones (9).
- Docs: README (uploads, `--form`), CONTRIBUTING (table records the part).

## As built

- The table records `Part` and `Parts`; `Upload` stays a bool. `file` joined the reserved option names in the generator.
- `internal/form` takes `most int64` (not `max`, which is a built-in). A file that grows after the check is caught by a limited read.
- `callBody` returns a `payload` (data, content type, parts). A dry run shows `{"multipart": [...]}` for both `--file` and `--form`, and a text part of `--form` shows only its name and size.
- The old refusal, `operation_refuse.go` and its "wink api" hint are gone.
- Review of #59: `--form` is refused with GET and HEAD; `checked` became the `afterCheck` argument of an unexported `build`; the open uses `O_NONBLOCK` and a `Stat` of the open file, so a pipe swapped in after the check is refused; the cap is documented as one of file bytes; `--timeout` is named in the help and README.
