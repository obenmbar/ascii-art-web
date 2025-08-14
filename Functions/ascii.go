package asciiart

import (
	"net/http"
	"text/template"
)

// Ascii handles POST requests to generate ASCII art from form input.  
// Writes the result to the response or returns an HTTP error if processing fails.
func Ascii(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "405 - Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/ascii-art" {
		http.Error(w, "404 - Page Not Found", http.StatusNotFound)
		return
	}
	temp, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "500 - Internal Server Error", http.StatusInternalServerError)
		return
	}

	Text := r.FormValue("text")
	Banner := r.FormValue("banner")

	allowedBanners := map[string]bool{
		"standard":   true,
		"shadow":     true,
		"thinkertoy": true,
	}
	
	if !allowedBanners[Banner] {
		http.Error(w, "404 - Not Found", http.StatusNotFound)
		return
	}

	textOutput, err := GenerateASCII(Text, Banner)
	if err != nil {
		if err.Error() == "failed to read banner file" {
			http.Error(w, "500 - Internal Server Error", http.StatusInternalServerError)
			return
		}

		http.Error(w, "400 - Bad Request", http.StatusBadRequest)
		return
	}

	if err := temp.Execute(w, textOutput); err != nil {
		http.Error(w, "500 - Internal Server Error", http.StatusInternalServerError)
		return
	}
}
