# Events API

A simple REST API built with Go and Gin framework for managing events. This project was created as a learning exercise to practice Go web development.

## Features

- User authentication with JWT tokens
- CRUD operations for events
- User registration and login
- SQLite database
- Password hashing with bcrypt
- Authorization middleware

## Technologies Used

- Go
- Gin (Web framework)
- SQLite (Database)
- JWT (Authentication)
- Bcrypt (Password hashing)

## API Endpoints

### Users

- `POST /signup` - Register a new user
- `POST /login` - Login and receive JWT token

### Events

- `GET /events` - Get all events
- `GET /events/:id` - Get event by ID
- `POST /events` - Create new event (requires authentication)
- `PUT /events/:id` - Update event (requires authentication)
- `DELETE /events/:id` - Delete event (requires authentication)

## Running the Project

```bash
go run main.go
```

The server will start on `http://localhost:8080`

## Notes

This is a practice project for learning Go and building REST APIs.
