# vgit - Distributed Version Control System

A fully functional distributed version control system built from scratch in Go, implementing Git's core functionality and the Smart HTTP protocol.

## 🚀 Features

### Core Commands
- ✅ **Repository Management**: `init`, `clone`
- ✅ **Staging & Commits**: `add`, `commit`, `status`, `diff`
- ✅ **History**: `log`
- ✅ **Branching**: `branch`, `checkout`, `merge` (fast-forward)
- ✅ **Remote Operations**: `remote`, `fetch`, `pull`, `push`

### Technical Highlights
- **Object Storage**: SHA-1 content addressing with zlib compression
- **Index/Staging Area**: Binary format compatible with Git
- **Smart HTTP Protocol**: Full implementation for clone/fetch/push
- **Packfile Format**: Parsing and generation of Git packfiles
- **Authentication**: Environment variable support for credentials
- **Remote Management**: Multiple remote repositories with nicknames

## 📦 Installation

```bash
# Clone the repository
git clone https://github.com/vishalp23/Distributed-Version-Control
cd Distributed-Version-Control

# Build and install
go build -o vgit cmd/vgit/main.go
sudo mv vgit /usr/local/bin/

# Verify installation
vgit init
```

## 🔧 Configuration

Set up your credentials (optional, for push operations):

```bash
# Add to ~/.zshrc or ~/.bashrc
export VGIT_USERNAME="your-github-username"
export VGIT_TOKEN="your-github-personal-access-token"
```

To generate a GitHub Personal Access Token:
1. Go to GitHub Settings → Developer settings → Personal access tokens
2. Generate new token (classic)
3. Select `repo` scope
4. Copy the token

## 📖 Usage

### Basic Workflow

```bash
# Initialize a new repository
vgit init

# Stage and commit files
echo "Hello World" > file.txt
vgit add file.txt
vgit commit "Initial commit"

# View status and history
vgit status
vgit log
```

### Branching

```bash
# Create and switch to a new branch
vgit branch feature
vgit checkout feature

# Make changes and commit
echo "New feature" >> file.txt
vgit add file.txt
vgit commit "Add feature"

# Merge back to main
vgit checkout main
vgit merge feature
```

### Remote Operations

```bash
# Add a remote repository
vgit remote add origin https://github.com/username/repo

# Clone a repository
vgit clone https://github.com/username/repo

# Fetch changes
vgit fetch origin

# Pull changes (fetch + merge)
vgit pull origin

# Push changes
vgit push origin main
```

## 🏗️ Architecture

```
vgit/
├── cmd/vgit/           # CLI entry point
├── internal/
│   ├── commands/       # High-level commands (add, commit, push, etc.)
│   ├── object/         # Object storage (blob, tree, commit)
│   ├── index/          # Staging area implementation
│   ├── network/        # Smart HTTP protocol
│   ├── packfile/       # Packfile parsing and generation
│   └── config/         # Configuration management
└── docs/               # Documentation
```

## 🔍 How It Works

### Object Storage
- **Blobs**: Store file contents
- **Trees**: Represent directory structures
- **Commits**: Snapshots with metadata and parent references
- Objects are stored in `.git/objects/` using SHA-1 hashing

### Smart HTTP Protocol
1. **Discovery**: Query remote refs via `git-upload-pack` or `git-receive-pack`
2. **Negotiation**: Exchange want/have commits to minimize data transfer
3. **Packfile Transfer**: Compressed bundle of objects
4. **Update Refs**: Update local or remote references

### Merge Algorithm
- **Fast-Forward**: Move HEAD forward if no divergence
- **Ancestry Check**: Traverse commit graph to detect relationships
- **Three-Way Merge**: (Future enhancement)

## 🧪 Testing

```bash
# Create a test repository
mkdir test-repo && cd test-repo
vgit init

# Test basic operations
echo "test" > file.txt
vgit add file.txt
vgit commit "Test commit"
vgit log
vgit status
```

## 📚 Learning Resources

This project demonstrates:
- Git's internal object model
- Distributed version control architecture
- Network protocols (HTTP, pkt-line)
- Binary file formats and compression
- Graph algorithms (commit ancestry)
- Authentication and security

## 🛠️ Future Enhancements

- [ ] Three-way merge with conflict detection
- [ ] Delta compression (OBJ_OFS_DELTA, OBJ_REF_DELTA)
- [ ] SSH protocol support
- [ ] Credential helper integration
- [ ] Interactive rebase
- [ ] Stash functionality
- [ ] Annotated tags
- [ ] Submodules

## 📄 License

MIT License - feel free to use this project for learning and experimentation.

## 🤝 Contributing

This is a learning project, but contributions and suggestions are welcome!

## 🙏 Acknowledgments

Built to understand Git's internals and the Smart HTTP protocol. Inspired by the official Git documentation and protocol specifications.

---

**Note**: This is an educational implementation. For production use, please use the official Git client.
