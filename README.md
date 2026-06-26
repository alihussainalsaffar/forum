# Forum Web Application

A lightweight forum web application built with **Golang** and **SQLite3**, featuring user authentication, posting, filtering, and a responsive UI.

## Features
- User authentication with login & registration  
- Post creation, filtering, and liking/disliking  
- SQLite database with predefined schema (`sql/tables.sql`)  
- Responsive design with CSS & templates  
- Ready-to-run locally or in Docker  

---

## Getting Started

### Prerequisites
- [Go 1.21+](https://go.dev/dl/)  
- [Docker](https://docs.docker.com/get-docker/) (for containerized run)  

---

### Run Locally (VS Code or Terminal)

1. Open the project in **VS Code**.  
2. Navigate to the project directory:
   ```bash
   cd forum
   ```
3. Run the application:
   ```bash
   go run .
   ```
4. Visit the app at [http://localhost:8080](http://localhost:8080).  

---

### Run with Docker

1. Build the image (don’t forget the dot at the end):
   ```bash
   docker image build -t <name_for_your_image> .
   ```
2. Run the container:
   ```bash
   docker run -d --name <name_for_your_container> -p 8080:8080 <the_name_of_your_image>
   ```
3. Visit [http://localhost:8080](http://localhost:8080).  

---

## Project Structure
```
forum/
│── Dockerfile
│── go.mod / go.sum
│── main.go
│── forum.db
│── sql/          # Database schema (tables.sql)
│── static/       # CSS, favicon, assets
│── templates/    # HTML templates
│── utils/        # Go utility files (handlers, database, login, etc.)
```

---

## Database
- Pre-configured SQLite database `forum.db`.  
- Schema is available in `sql/tables.sql`.  
- To reset database, delete `forum.db` and run schema manually with SQLite3.  

---

## License
This project is licensed under the MIT License.  

## Contribution Note

This project was developed collaboratively in **Reboot 01**.
I contributed to implementation and development tasks as part of the team.
Git history does not reflect individual contributions due to shared development workflow.
