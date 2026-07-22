# 🚀 PokeGO - CLI Pokedex in Go

![Go Version](https://img.shields.io/badge/Go-1.26.4-00ADD8?style=flat&logo=go)

PokeGO is a command-line interface (CLI) application built entirely in **Golang**. It allows users to manage their own Pokémon collection (Pokedex) with basic CRUD-style operations (Create, Read, Delete), featuring data persistence using JSON.

This project was built as a comprehensive hands-on practice to master Go fundamentals and idiomatic conventions.

## ✨ Features

* **Interactive Menu:** Friendly terminal interface for easy user navigation.
* **Add Pokémon:** Register new Pokémon with custom attributes (Name, Type, Health Points, Attack Points, and Defense Points). Automatically generates a safe random numeric ID.
* **Tabular View:** Displays the full Pokémon collection formatted into a clean, ASCII table in the terminal.
* **Safe Deletion:** Delete Pokémon by their numerical index with boundary checking (slice bounds validation) to prevent runtime memory *panics*.
* **Data Persistence (JSON):** Automatically reads from and saves to a local `pokemon.json` file, ensuring no data loss when closing the application.

## 🏗️ Project Architecture

The project follows a clean, modular structure following Go software design best practices:

* `main.go`: Entry point of the application. Handles the main loop, interactive menu, and safe terminal user input parsing via `bufio.Scanner`.
* `pokemon/`: Package containing the domain logic, `Pokemon` struct definition, constructor (`New()`), and collection management methods.
* `fileUtility/`: Abstrakt infrastructure package handling file persistence (reading and writing) using modern Go packages (`os.WriteFile` and `os.ReadFile`).

## 🛠️ Technologies & Dependencies

* **Language:** [Go (Golang)](https://go.dev/)
* **JSON Processing:** Standard library `encoding/json`
* **External Package:** `github.com/Pallinder/go-randomdata` (Used for generating unique numeric IDs).

## 🚀 How to Run

1.  Clone this repository to your local machine:
    ```bash
    git clone https://github.com/your-username/pokego.git
    cd pokego
    ```
2.  Install dependencies:
    ```bash
    go mod tidy
    ```
3.  Run the application:
    ```bash
    go run main.go
    ```

## 🧠 Key Learnings

This project demonstrates practical mastery of the following Go concepts:
- Data types, `Structs`, and Struct Tags (`json:"..."`).
- Idiomatic use of dynamic *Slices*, including slice expressions (`slice[start:end]`) and the variadic spread operator (`...`).
- Control flow and `for / range` loops.
- Go error handling patterns (multiple return values, evaluating specific errors like `os.ErrNotExist`).
- Safe user input handling from standard input (`os.Stdin`).

---
*Built with 💻 and Go.*
