# vgit: A Git Implementation in Go

**vgit** is a lightweight, educational implementation of a distributed version control system, built from scratch in Go. It mimics the core functionality of Git to demonstrate how version control systems work under the hood.

This project was built to understand the internals of Git: **Objects** (Blobs, Trees, Commits), **References** (Branches, HEAD), and the **Index** (Staging Area).

## 🚀 Features Implemented

### Core Plumbing (The Engine)
*   **`init`**: Initialize a new `.git` repository structure.
*   **`hash-object`**: Hash and store file content (Blobs).
*   **`cat-file`**: Inspect the content of any object.
*   **`write-tree`**: Create a Tree object from the Index.
*   **`commit-tree`**: Create a Commit object.

### Porcelain (The User Interface)
*   **`add`**: Stage files to the Index (Staging Area).
*   **`commit`**: Create a new commit from staged changes.
*   **`log`**: View the commit history.
*   **`branch`**: Create new branches.
*   **`checkout`**: Switch between branches or commits (Time Travel).

## 🛠️ Installation

You can build and install `vgit` using Go:

```bash
# Clone the repository
git clone https://github.com/vishalpatil/Distributed-Version-Control.git
cd Distributed-Version-Control

# Build and install
go install ./cmd/vgit
```

Ensure your Go bin directory is in your PATH. Alternatively, you can build it locally:

```bash
go build -o vgit cmd/vgit/main.go
sudo mv vgit /usr/local/bin/
```

## 📖 Usage Guide

### 1. Initialize a Repository
```bash
mkdir my-project
cd my-project
vgit init
```

### 2. Stage and Commit Changes
```bash
echo "Hello World" > hello.txt
vgit add hello.txt
vgit commit -m "Initial commit"
```

### 3. View History
```bash
vgit log HEAD
```

### 4. Branching
```bash
vgit branch feature-x
vgit checkout feature-x

echo "New Feature" > feature.txt
vgit add feature.txt
vgit commit -m "Add feature x"
```

### 5. Switch Back to Master
```bash
vgit checkout master
# feature.txt will disappear!
```

## 🧠 How It Works

*   **Objects**: All data is stored in `.git/objects`. Files are **Blobs**, directories are **Trees**, and snapshots are **Commits**.
*   **Addressing**: Everything is content-addressable using SHA-1 hashes.
*   **References**: Branches are simple text files in `.git/refs/heads/` containing the hash of the latest commit.
*   **Index**: The staging area is a binary file `.git/index` that tracks what will go into the next commit.

## 🔮 Future Improvements

This is a basic implementation. Possible extensions include:
*   **`status`**: Show modified/unstaged files.
*   **`diff`**: Show line-by-line changes.
*   **`merge`**: Combine branches.
*   **`clone/push/pull`**: Remote repository interaction.

---
*Built for learning purposes.*
