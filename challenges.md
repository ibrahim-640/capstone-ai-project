# Extension Challenges

Ready to level up? Try these challenges to learn more Go!

## Challenge 1: Add a New Route

**Goal:** Create a second page at `/about`

**Steps:**
1. Add another `http.HandleFunc` for "/about"
2. Make it return a different message
3. Test by visiting `http://localhost:8080/about`

**Hint:**
```go
http.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "This is the about page!")
})