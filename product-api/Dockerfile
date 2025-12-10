# Stage 1: The Build Stage
# Use the official Go image for building the application.
FROM golang:1.22-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy the go.mod file
COPY go.mod ./

# Download dependencies (this step is cached unless go.mod changes)
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the Go application
# -o: specifies the output name of the binary (conventionally named 'api')
# -ldflags: -s removes the debug information, -w removes the DWARF symbol table (resulting in a tiny binary)
# -a: forces rebuilding of packages that are already up-to-date
RUN CGO_ENABLED=0 go build -a -installsuffix netgo -ldflags '-s -w' -o api .

# ---

# Stage 2: The Final (Runtime) Stage
# Use a minimal base image like 'scratch' or 'alpine' to run the application.
# 'scratch' is the smallest, but 'alpine' is often used for slightly easier debugging/dependencies.
FROM alpine:latest

# Set the working directory for the final image
WORKDIR /root/

# Copy the compiled binary from the 'builder' stage
# This binary is the ONLY thing copied from the previous stage.
COPY --from=builder /app/api .

# Expose the port the API service listens on (e.g., 8080)
EXPOSE 8082

# The command to run the executable
CMD ["./api"]