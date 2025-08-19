# RV - Repository Viewer

A simple command-line tool written in Go that displays the structure and contents of a repository in a formatted XML-like output. The tool respects `.gitignore` files and automatically excludes `.git` directories.

## Usage

```bash
rv <directory>
```

### Examples

View current directory:
```bash
rv .
```

View a specific directory:
```bash
rv /path/to/project
```

### Output Format

The tool generates output in the following format:

```xml
<repository>
src/
  main.go
  utils.go
docs/
  README.md
</repository>
<fileview name='src/main.go'>
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
</fileview>
<fileview name='docs/README.md'>
# Project Documentation
This is the project documentation.
</fileview>
```
