package main

import (
	"fmt"       // Used for printing and formatting text - this is like your communication tool to show messages in terminal and browser
	"net/http"  // Provides tools for building web servers - this package contains everything needed to create web servers, handle requests, and send responses
	"strings"   // Helps with manipulating text (strings) - useful for processing names and URLs by trimming, replacing, or modifying text
)

func main() {
	// Route registration:
	// When users visit "/", run homeHandler - this sets up the main homepage route
	http.HandleFunc("/", homeHandler)

	// When users visit "/hello/<anything>", run helloHandler - this sets up dynamic routes that can handle any name after /hello/
	http.HandleFunc("/hello/", helloHandler)

	// Inform the user that the server is running - these messages appear in your terminal to confirm everything started correctly
	fmt.Println("Server starting on http://localhost:8080")
	fmt.Println("Routes:")
	fmt.Println("  GET /           - Home page")
	fmt.Println("  GET /hello/name - Personalized greeting")

	// Start the web server on port 8080.
	// ListenAndServe makes the program wait for incoming web requests on port 8080
	// The 'nil' means use default settings
	// If something goes wrong, print the error.
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("Error starting server: %s\n", err)
	}
}

// ==============================
// HOME PAGE HANDLER
// ==============================
// This function runs whenever someone visits the main page (http://localhost:8080)
// w http.ResponseWriter - this is how we send data back to the browser (like writing a letter)
// r *http.Request - this contains information about what the browser requested (like reading the address on an envelope)
func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Tell the browser that we are returning HTML
	// This header tells the browser "I'm sending you a web page, please render it as HTML, not plain text"
	w.Header().Set("Content-Type", "text/html")

	// Write an entire HTML page to the browser using fmt.Fprintf() and a backtick string.
	// The backticks (`) allow us to write multi-line strings easily
	// fmt.Fprintf sends this HTML content to the browser through the ResponseWriter (w)
	fmt.Fprintf(w, `
<!DOCTYPE html>
<html>
<head>
    <title>Go Web Server</title>
    <style>
        /* CSS STYLING - This makes the page look nice */
        body {
            font-family: Arial, sans-serif;  /* Use clean, easy-to-read fonts */
            max-width: 800px;                /* Limit page width for better reading */
            margin: 0 auto;                  /* Center the page horizontally */
            padding: 40px 20px;              /* Add space around edges */
            background: #f5f5f5;             /* Light gray background */
        }
        .container {
            background: white;               /* White content area */
            padding: 40px;                   /* Space inside container */
            border-radius: 10px;             /* Rounded corners */
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);  /* Subtle shadow for depth */
        }
        h1 {
            color: #3366cc;                  /* Blue header color */
            text-align: center;              /* Center the title */
        }
        p {
            line-height: 1.6;                /* Comfortable line spacing */
            color: #333;                     /* Dark gray text */
        }
        .links {
            text-align: center;              /* Center the navigation links */
            margin: 30px 0;                  /* Space above and below links */
        }
        .links a {
            display: inline-block;           /* Make links behave like buttons */
            margin: 0 10px;                  /* Space between links */
            padding: 10px 20px;              /* Button-like padding */
            background: #3366cc;             /* Blue background */
            color: white;                    /* White text */
            text-decoration: none;           /* Remove underline */
            border-radius: 5px;              /* Rounded corners */
        }
        .links a:hover {
            background: #254e9e;             /* Darker blue on hover */
        }
        .features {
            background: #f8f9fa;             /* Light gray background for features */
            padding: 20px;                   /* Inner spacing */
            border-radius: 5px;              /* Slightly rounded corners */
            margin: 20px 0;                  /* Space around features box */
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
                <li>Built with Go - Using Go's powerful standard library</li>
                <li>Multiple routes - Home page and personalized greeting pages</li>
                <li>HTML and CSS - Properly formatted and styled web pages</li>
                <li>Easy to understand - Clean code with clear explanations</li>
            </ul>
        </div>
        
        <div class="links">
            <!-- These links point to the Hello handler -->
            <!-- When clicked, they navigate to /hello/ with different names -->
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

// ==============================
// HELLO PAGE HANDLER (Dynamic)
// ==============================
// This function runs when someone visits any URL starting with /hello/
// It's called "dynamic" because it changes based on the URL
func helloHandler(w http.ResponseWriter, r *http.Request) {
	// Extract the name by removing "/hello/" from the URL path
	// Example: if URL is "/hello/John", this removes "/hello/" and leaves "John"
	name := strings.TrimPrefix(r.URL.Path, "/hello/")

	// If no name was provided (e.g. someone visits "/hello/"), default to Guest
	// This prevents errors and provides a friendly default
	if name == "" {
		name = "Guest"
	}

	// URLs use "%20" for spaces, so convert them back to actual spaces
	// Example: "John%20Doe" becomes "John Doe"
	name = strings.ReplaceAll(name, "%20", " ")

	// Return an HTML response - tell browser we're sending HTML
	w.Header().Set("Content-Type", "text/html")

	// %s inserts the name inside the HTML in two places
	// The first %s goes in the <title>, the second %s goes in the <h1>
	// The 'name' variable is provided twice at the end to fill both %s placeholders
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
            background: #e8f4f8;             /* Light blue background - different from home page */
        }
        .container {
            background: white;
            padding: 40px;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
            text-align: center;               /* Center all content */
        }
        h1 {
            color: #2c3e50;                  /* Dark blue-gray color */
            margin-bottom: 20px;
        }
        .back-link {
            display: inline-block;           /* Make it behave like a button */
            margin-top: 20px;                /* Space above the link */
            padding: 10px 20px;              /* Button-like padding */
            background: #3366cc;             /* Consistent blue color */
            color: white;                    /* White text */
            text-decoration: none;           /* Remove underline */
            border-radius: 5px;              /* Rounded corners */
        }
        .back-link:hover {
            background: #254e9e;             /* Darker blue on hover */
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>Hello, %s! 👋</h1>               <!-- This %s gets replaced with the name -->
        <p>Welcome to your personalized greeting page.</p>
        <p>This page demonstrates dynamic content in Go web servers - the content changes based on the URL!</p>
        <a href="/" class="back-link">Back to Home</a>  <!-- Link back to main page -->
    </div>
</body>
</html>
    `, name, name)  // These two 'name' variables fill the two %s placeholders in order
}