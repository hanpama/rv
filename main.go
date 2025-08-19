package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	ignore "github.com/sabhiram/go-gitignore"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: rv <directory>")
		os.Exit(1)
	}
	dir := os.Args[1]

	var ig *ignore.GitIgnore
	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); err == nil {
		ig, _ = ignore.CompileIgnoreFile(filepath.Join(dir, ".gitignore"))
	}

	files := []string{}
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		relPath, _ := filepath.Rel(dir, path)
		if relPath == "." || (ig != nil && ig.MatchesPath(relPath)) || relPath == ".git" || strings.HasPrefix(relPath, ".git/") {
			if d.IsDir() && (ig != nil && ig.MatchesPath(relPath) || relPath == ".git") {
				return filepath.SkipDir
			}
			return nil
		}

		if !d.IsDir() {
			files = append(files, relPath)
		}
		return nil
	})

	fmt.Println("<repository>")
	printDirStructure(dir, "", ig)
	fmt.Println("</repository>")

	for _, file := range files {
		fmt.Printf("<fileview name='%s'>\n", file)
		printFileContent(filepath.Join(dir, file))
		fmt.Println("</fileview>")
	}
}

func printDirStructure(base, prefix string, ig *ignore.GitIgnore) {
	entries, _ := os.ReadDir(filepath.Join(base, prefix))
	for _, entry := range entries {
		path := filepath.Join(prefix, entry.Name())
		if (ig != nil && ig.MatchesPath(path)) || entry.Name() == ".git" {
			continue
		}
		if entry.IsDir() {
			fmt.Println(path + "/")
			printDirStructure(base, path, ig)
		} else {
			fmt.Println("  " + entry.Name())
		}
	}
}

func printFileContent(filepath string) {
	file, err := os.Open(filepath)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(strings.ReplaceAll(line, "<", "&lt;")) // escape XML
	}
}
