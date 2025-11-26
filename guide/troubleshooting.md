
## File 3: `guide/troubleshooting.md`

```markdown
# Troubleshooting Guide

## Common Issues and Solutions

### ❌ "go: command not found"
**Problem:** Go isn't installed or not in your PATH.

**Solutions:**
- **Windows:** Download from https://golang.org/dl/ and run the installer
- **Mac:** `brew install go` or download from official site
- **Linux:** `sudo apt install golang-go`

### ❌ "address already in use"
**Problem:** Port 8080 is being used by another program.

**Solutions:**
- Change the port in your code from `:8080` to `:8081`
- Or find and stop the program using port 8080

### ❌ "cannot find package"
**Problem:** You're not in the right directory.

**Solutions:**
- Make sure you're in the same folder as your `main.go` file
- Run `pwd` to check your current directory
- Use `cd` to navigate to the correct folder

### ❌ File won't save
**Problem:** Permission issues or editor problems.

**Solutions:**
- Make sure you have write permissions to the folder
- Try using a different text editor (VS Code recommended)

### ❌ Browser shows "cannot connect"
**Problem:** Server isn't running or wrong URL.

**Solutions:**
- Make sure the server is running (you should see the start message)
- Check that you're using `http://localhost:8080` not `https`
- Ensure no typos in the URL

## Still Stuck?
1. Restart your terminal
2. Close and reopen your text editor
3. Make sure Go is installed: `go version`
4. Check you're in the right folder: `ls main.go` should show your file