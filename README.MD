# 🎨 ASCII Art Web Generator  

## 📜 Description  
This project is a web-based ASCII art generator built in Go (Golang).  
It allows users to enter text, select a banner style (`standard`, `shadow`, or `thinkertoy`), and generate styled ASCII art directly from a browser.  

---

## 👥 Authors  
-Othmane Benmbarek

-BEMAMORY Loïc

-Mohamed NOURI

---

## 🚀 Usage — How to Run  

1. **Clone the repository**  
```bash
git clone https://learn.zone01oujda.ma/git/bnomenja/ascii-art-web.git
cd ascii-art-web
```

2. **Run the server**  
```bash
go run main.go
```

3. **Open in browser**  
Go to:  
```
http://localhost:8080
```

4. **Generate ASCII Art**  
- Type your text in the input field.  
- Choose one of the banners: `standard`, `shadow`, or `thinkertoy`.  
- Click **Generate** to see your ASCII art.  

---

## 🛠 Implementation Details — Algorithm  

1. **Route Handling**  
   - `GET /` → Serves the HTML form (`index.html`).  
   - `POST /ascii-art` → Handles ASCII generation request.  

2. **Input Validation**  
   - Rejects any request that is not `POST`.  
   - Checks that `banner` is one of the allowed values (`standard`, `shadow`, `thinkertoy`).  
   - Returns `404` if banner is invalid.  

3. **ASCII Art Generation**  
   - Reads the corresponding banner file from the `banners/` folder.  
   - Checks if the text is valid or if there is any error in the server.
   - Converts each character in the input text into its ASCII art.  

4. **Error Handling**  
   - ✅ **Success** → HTTP `200`  
   - ⚠️ **Client error** (invalid input) → HTTP `400`  
   - ❌ **Client error** Mission resource (banner/template not found) → HTTP `404`  
   - 💥 **Server error** → HTTP `500`   
