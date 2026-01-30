//
// Inspired by sprite-files.ts:
//  https://gist.github.com/rsaksida/a0484418dd562d2bc1fd310d5a108e20
//

package main

import (
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	flag "github.com/spf13/pflag"
)

const usage = `Usage:
  sprite-files upload [-r] [-v] <sprite-name> <local-path> [remote-path]
  sprite-files download [-v] <sprite-name> <remote-path> [local-file]

Options:
  -r, --recursive    Recursively upload a directory
  -v, --verbose      Show detailed progress

Arguments:
  remote-path defaults to the local filename for upload
  local-file defaults to the remote filename for download

Environment:
  SPRITE_TOKEN       API token for the sprite (required)`

var verbose bool

func printUsage() {
	fmt.Fprintln(os.Stderr, usage)
	os.Exit(1)
}

func logVerbose(format string, args ...interface{}) {
	if verbose {
		fmt.Fprintf(os.Stderr, "[verbose] "+format+"\n", args...)
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Error: missing command")
		printUsage()
	}

	command := os.Args[1]
	if command != "upload" && command != "download" {
		fmt.Fprintf(os.Stderr, "Error: unknown command %q\n", command)
		printUsage()
	}

	token := os.Getenv("SPRITE_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "Error: SPRITE_TOKEN environment variable not set")
		os.Exit(1)
	}

	if command == "upload" {
		uploadCmd(os.Args[2:], token)
	} else if command == "download" {
		downloadCmd(os.Args[2:], token)
	}
}

func uploadCmd(args []string, token string) {
	fs := flag.NewFlagSet("upload", flag.ExitOnError)
	recursive := fs.BoolP("recursive", "r", false, "Recursively upload a directory")
	fs.BoolVarP(&verbose, "verbose", "v", false, "Show detailed progress")
	fs.Parse(args)

	remaining := fs.Args()
	if len(remaining) < 2 {
		fmt.Fprintln(os.Stderr, "Error: missing required arguments")
		printUsage()
	}

	spriteName := remaining[0]
	localPath := remaining[1]
	remotePath := ""
	if len(remaining) > 2 {
		remotePath = remaining[2]
	}

	logVerbose("sprite: %s", spriteName)
	logVerbose("local path: %s", localPath)
	logVerbose("remote path: %s", remotePath)

	info, err := os.Stat(localPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if info.IsDir() {
		if !*recursive {
			fmt.Fprintf(os.Stderr, "Error: %s is a directory, use -r to upload recursively\n", localPath)
			os.Exit(1)
		}
		logVerbose("uploading directory recursively")
		uploadDirectory(localPath, spriteName, remotePath, token)
	} else {
		uploadFile(localPath, spriteName, remotePath, token)
	}
}

func uploadDirectory(localPath, spriteName, remoteBase, token string) {
	baseDir := filepath.Clean(localPath)
	baseName := filepath.Base(baseDir)

	var fileCount int
	err := filepath.WalkDir(localPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(baseDir, path)
		if err != nil {
			return err
		}

		var destPath string
		if remoteBase != "" {
			destPath = filepath.Join(remoteBase, relPath)
		} else {
			destPath = filepath.Join(baseName, relPath)
		}
		// Normalize to forward slashes for the API
		destPath = filepath.ToSlash(destPath)

		uploadFile(path, spriteName, destPath, token)
		fileCount++
		return nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error walking directory: %v\n", err)
		os.Exit(1)
	}

	logVerbose("uploaded %d files total", fileCount)
}

func uploadFile(localPath, spriteName, remotePath, token string) {
	file, err := os.Open(localPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %s: %v\n", localPath, err)
		os.Exit(1)
	}
	defer file.Close()

	destPath := remotePath
	if destPath == "" {
		destPath = filepath.Base(localPath)
	}

	u, _ := url.Parse(fmt.Sprintf("https://api.sprites.dev/v1/sprites/%s/fs/write", spriteName))
	q := u.Query()
	q.Set("path", destPath)
	q.Set("mkdir", "true")
	u.RawQuery = q.Encode()

	logVerbose("PUT %s", u.String())

	req, err := http.NewRequest("PUT", u.String(), file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating request: %v\n", err)
		os.Exit(1)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error making request: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	logVerbose("response: %d %s", resp.StatusCode, resp.Status)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "Error uploading %s: %d %s\n", localPath, resp.StatusCode, resp.Status)
		if len(body) > 0 {
			fmt.Fprintln(os.Stderr, string(body))
		}
		os.Exit(1)
	}

	fmt.Printf("Uploaded %s to %s:%s\n", localPath, spriteName, destPath)
}

func downloadCmd(args []string, token string) {
	fs := flag.NewFlagSet("download", flag.ExitOnError)
	fs.BoolVarP(&verbose, "verbose", "v", false, "Show detailed progress")
	fs.Parse(args)

	remaining := fs.Args()
	if len(remaining) < 2 {
		fmt.Fprintln(os.Stderr, "Error: missing required arguments")
		printUsage()
	}

	spriteName := remaining[0]
	remotePath := remaining[1]
	localPath := ""
	if len(remaining) > 2 {
		localPath = remaining[2]
	}

	logVerbose("sprite: %s", spriteName)
	logVerbose("remote path: %s", remotePath)
	logVerbose("local path: %s", localPath)

	u, _ := url.Parse(fmt.Sprintf("https://api.sprites.dev/v1/sprites/%s/fs/read", spriteName))
	q := u.Query()
	q.Set("path", remotePath)
	u.RawQuery = q.Encode()

	logVerbose("GET %s", u.String())

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating request: %v\n", err)
		os.Exit(1)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error making request: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	logVerbose("response: %d %s", resp.StatusCode, resp.Status)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "Error downloading %s: %d %s\n", remotePath, resp.StatusCode, resp.Status)
		if len(body) > 0 {
			fmt.Fprintln(os.Stderr, string(body))
		}
		os.Exit(1)
	}

	destPath := localPath
	if destPath == "" {
		destPath = "./" + filepath.Base(remotePath)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading response: %v\n", err)
		os.Exit(1)
	}

	logVerbose("writing %d bytes to %s", len(data), destPath)

	err = os.WriteFile(destPath, data, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Downloaded %s:%s to %s\n", spriteName, remotePath, destPath)
}
