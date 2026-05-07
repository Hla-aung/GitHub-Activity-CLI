# GitHub Activity CLI

A simple command-line tool to fetch and display a GitHub user's recent public activity.

## Project URL

https://roadmap.sh/projects/github-user-activity

## Features

- Fetches recent public events for a GitHub user
- Supports custom event limits with a flag
- Shows readable, colorized output in the terminal
- Handles common GitHub events:
  - PushEvent
  - IssuesEvent
  - WatchEvent
  - CreateEvent
  - Fallback output for all other event types

## Requirements

- Go 1.26+
- Internet connection (uses GitHub REST API)

## Installation

Clone the repository and move into the project directory:

```bash
git clone <your-repo-url>
cd gh-activity
```

Install dependencies:

```bash
go mod tidy
```

Build the binary:

```bash
go build -o gh-activity
```

## Usage

Run with Go:

```bash
go run . <github-username>
```

Run with a custom limit:

```bash
go run . <github-username> --limit 10
```

Or using the built binary:

```bash
./gh-activity <github-username> -l 10
```

## Command Reference

```text
gh-activity [username] [flags]

Flags:
	-l, --limit int   limit number of events (default 15)
```

## Example Output

```text
Fetching activity for octocat...
- Pushed 2 commit(s) to octocat/Hello-World
- Starred golang/go
- Created branch in octocat/Spoon-Knife
```

## Error Cases

- No username provided: returns an error asking for a GitHub username
- Invalid username or API failure: returns an error indicating the fetch failed
- No recent activity: returns an error stating no recent activity

## How It Works

1. Reads username and optional limit from CLI arguments
2. Calls GitHub API endpoint:
   - `https://api.github.com/users/{username}/events?per_page={limit}`
3. Decodes JSON response into event structs
4. Formats events into concise terminal output

## Notes

- This tool reads only public activity.
- GitHub API rate limits may apply for unauthenticated requests.
