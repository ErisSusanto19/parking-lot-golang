# CLI Parking System (Go)

A simple command-line application simulating an automated parking lot ticketing system. This project was created as part of a technical test for a Back-End Developer position.

## Prerequisites

*   Go version 1.25.3 or newer.

## Running the Application

1.  Open your terminal and navigate to the project's root directory.
2.  Run the program using the following command:
    ```bash
    go run .
    ```
3.  The application will start in interactive mode. Type `help` to see the list of available commands.

## Available Commands

*   `create_parking_lot {capacity}`: Creates a parking lot with the specified number of slots.
*   `park {car_number}`: Parks a car and allocates the nearest available slot.
*   `leave {car_number} {hours}`: A car leaves after a number of hours, and the charge is calculated.
*   `status`: Displays the current status of all occupied parking slots.
*   `help`: Shows this help message.
*   `exit`: Exits the application.