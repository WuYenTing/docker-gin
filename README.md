<!-- 
. 
├── cmd/               
│       
├── internal/     
│   ├── config/       
│   ├── dto/           
│   ├── handler/      
│   ├── model/        
│   ├── repository/   
│   ├── router/        
│   ├── service/      
│   ├── jwt/          
│   ├── middleware/   
│   └── utils/        
├── pkg/              
│   └── logger/         
├── api/              
│   └── swagger.json 
├── scripts/          
├── go.mod 
├── LICENSE 
├── Makefile          
└── README.md  -->

# Container Management System RESTful API
## Overview
This project is a RESTful API service designed for managing containerized environments (Docker/Kubernetes) and user data storage. It is built with a focus on high maintainability, low coupling, and robust concurrency control.

## Key Features
### User Data Management: 
Supports uploading various data types (CSV, JSON, images, application code) to isolated user-specific folders.
### Container Lifecycle Management: 
Implements basic operations for Docker or Kubernetes containers, including creation, starting, stopping, and deletion.
### Asynchronous Task Processing:
Designed for long-running tasks where the system returns a Job ID for status tracking.
### Concurrency Control: 
Ensures data consistency when multiple requests target the same resource (e.g., preventing simultaneous deletion and start-up of the same container).
### Middleware Integration: 
Includes automated logging, authentication, and centralized error handling.
### Graceful Shutdown (Optional): 
Ensures all running tasks are properly handled before the service terminates.
### Technical Architecture
The system follows a layered architecture to ensure a clear separation of concerns:
1. Web Framework: Powered by Gin (or equivalent) to provide a high-performance RESTful routing layer.
2. Dependency Injection (DI): Utilized across all modules to ensure low coupling and facilitate easier testing.
3. Data Access Layer (DAL): Implemented using abstract interfaces to allow seamless switching between PostgreSQL and SQLite.
4. Infrastructure Layer: Encapsulates the logic for interacting with the Docker SDK or Kubernetes API.

## Requirements & Installation
### Prerequisites
1. Go (version 1.18 or higher)
2. Docker or access to a Kubernetes cluster
3. PostgreSQL or SQLite