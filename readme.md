# CLI Note Taking App

A CLI-based note-taking application built in **Golang**, powered by the **Bubble Tea** framework for an interactive terminal user interface (TUI). This project utilizes a `Makefile` to streamline the build and run processes.

## 🚀 Features

* **Interactive TUI**: Navigate and manage notes using a keyboard-centric interface.
* **CRUD Operations**: Create, Read, Update, and Delete notes directly from your terminal.
* **Efficient Workflow**: Optimized for developers who prefer staying in the command line.

## 🛠️ Tech Stack

* **Language**: [Go (Golang)](https://go.dev/)
* **Framework**: [Bubble Tea](https://github.com/charmbracelet/bubbletea)
* **Build Tool**: Make

## 📦 Installation

Follow these steps to set up the project locally.

### Prerequisites

* **Go**: Ensure you have Go installed (version 1.21+ recommended).
    ```bash
    go version
    ```
* **Make**: (Optional) For using the provided Makefile commands.

### Steps

1.  **Clone the repository:**
    ```bash
    git clone [https://github.com/codePriyanshuRajAnand/cliNoteTakingApp.git](https://github.com/codePriyanshuRajAnand/cliNoteTakingApp.git)
    cd cliNoteTakingApp
    ```

2.  **Install dependencies:**
    Download the required Go modules.
    ```bash
    go mod tidy
    ```

## 💻 Usage

You can use the included `Makefile` to run or build the application easily.

### Run in Development Mode
To run the app immediately without generating a binary file:
```bash
make run