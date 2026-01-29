# web_game_stor

## Project Description
**web_game_stor** is a backend web application built with the **Go (Golang)** programming language. Based on its architecture, the project serves as a web server designed to function as a game store or digital library management system. It handles HTTP requests, manages game data, and processes user interactions.

## Key Features
* **HTTP Server:** A robust backend powered by Go's standard library or a web framework, initialized in `main.go`.
* **Request Handlers:** Modular logic located in the `/handlers` directory to manage different web routes (e.g., game listings, store pages, or API endpoints).
* **Data Persistence:** A dedicated `/base` layer for database connectivity and managing the data models for game storage.
* **Dependency Management:** Uses Go Modules (`go.mod`) for efficient third-party package management.

---

## Installation and Setup

To run this project locally, ensure you have [Go](https://go.dev/dl/) installed on your system.

### 1. Download and Navigate
Clone the repository and enter the directory:
```bash
git clone [https://github.com/LoLoL200/web_game_stor.git](https://github.com/LoLoL200/web_game_stor.git)
cd web_game_stor

2. Manage Dependencies

Download all necessary libraries and clean up the go.mod file:
Bash

go mod tidy

3. Run the Application

Start the server directly from the source code:
Bash

go run main.go
