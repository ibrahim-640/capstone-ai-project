package main

import (
	"fmt"
	"net/http"
	"strings"
)

func main() {
	// Register routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/hello/", helloHandler)

	fmt.Println("Server starting on http://localhost:8080")
	fmt.Println("Routes:")
	fmt.Println("  GET /           - Home page")
	fmt.Println("  GET /hello/name - Personalized greeting")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("Error starting server: %s\n", err)
	}
}

// Home page handler
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `
<!DOCTYPE html>
<html>
<head>
    <title>Go Web Server</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            max-width: 800px;
            margin: 0 auto;
            padding: 40px 20px;
            background: #f5f5f5;
        }
        .container {
            background: white;
            padding: 40px;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1 {
            color: #3366cc;
            text-align: center;
        }
        p {
            line-height: 1.6;
            color: #333;
        }
        .links {
            text-align: center;
            margin: 30px 0;
        }
        .links a {
            display: inline-block;
            margin: 0 10px;
            padding: 10px 20px;
            background: #3366cc;
            color: white;
            text-decoration: none;
            border-radius: 5px;
        }
        .links a:hover {
            background: #254e9e;
        }
        .features {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
            margin: 20px 0;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>Welcome to Go Web Server</h1>
        
        <p>This is a simple web server built with Go programming language.</p>
        
        <div class="features">
            <h3>Features:</h3>
            <ul>
                <li>Built with Go</li>
                <li>Multiple routes</li>
                <li>HTML and CSS</li>
                <li>Easy to understand</li>
            </ul>
        </div>
        
        <div class="links">
            <a href="/hello/Student">Hello Student</a>
            <a href="/hello/Friend">Hello Friend</a>
            <a href="/hello/Visitor">Hello Visitor</a>
        </div>
        
        <p>Try the personalized greeting feature by visiting /hello/YourName</p>
    </div>
</body>
</html>
    `)
}

// Hello page handler
func helloHandler(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/hello/")
	if name == "" {
		name = "Guest"
	}

	// Replace spaces in URL
	name = strings.ReplaceAll(name, "%20", " ")

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `
<!DOCTYPE html>
<html>
<head>
    <title>Hello %s</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            max-width: 600px;
            margin: 0 auto;
            padding: 40px 20px;
            background: #e8f4f8;
        }
        .container {
            background: white;
            padding: 40px;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
            text-align: center;
        }
        h1 {
            color: #2c3e50;
            margin-bottom: 20px;
        }
        .back-link {
            display: inline-block;
            margin-top: 20px;
            padding: 10px 20px;
            background: #3366cc;
            color: white;
            text-decoration: none;
            border-radius: 5px;
        }
        .back-link:hover {
            background: #254e9e;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>Hello, %s! 👋</h1>
        <p>Welcome to your personalized greeting page.</p>
        <p>This page demonstrates dynamic content in Go web servers.</p>
        <a href="/" class="back-link">Back to Home</a>
    </div>
</body>
</html>
    `, name, name)
}
