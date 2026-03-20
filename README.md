# file2prompt

Pipe file paths into `file2prompt` to format their contents as an LLM-ready prompt and copy it to your clipboard.

Binary files are automatically skipped. Output uses XML tags (`<file>`, `<file_path>`, `<file_content>`) so LLMs can clearly distinguish between files.

## Install

```bash
go install github.com/ndemir/file2prompt/cmd/file2prompt@latest
```

Requires `xclip` for clipboard support:

```bash
sudo apt install xclip
```

## Usage

```bash
find src/ -name '*.go' | file2prompt
```

The formatted contents are copied to your clipboard, ready to paste into an LLM.

## Output format

```xml
<file>
<file_path>src/main.go</file_path>
<file_content>
package main
...
</file_content>
</file>

---

<file>
<file_path>src/util.go</file_path>
<file_content>
package main
...
</file_content>
</file>
```
