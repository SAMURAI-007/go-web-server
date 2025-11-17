
# Go web server

A simple web server using golang , able to serve data, files and proccess request (the current main.go file is just a sample, used for testing golang net/http module. the complete project will contain full features)


## Features

 - Serving static web files
 - Listening and proccessing requests if configured
 - Simple routing
 - Configs available




## Quick Run

To run the server you will be able to edit the config file and start it right away

```yml
server:
  port: 8080
  root: "./www"
  log_requests: true
```
and after saving:
```bash
  go run .
```

