# Groupie Tracker

Groupie Tracker is a web application that visualizes and explores music artist data from a public API. It presents artists, their members, locations, concert dates, and relations in a modern, responsive, and user-friendly interface.

## Features

- **Artist Grid:** Browse all artists in a visually appealing, responsive grid.
- **Artist Details:** View detailed information about each artist, including members, locations, creation date, first album, and concert dates/locations.
- **Error Handling:** Friendly, themed error pages for missing or invalid routes.
- **API Integration:** Fetches and processes data from a public API using Go routines for performance.
- **Modern UI:** Consistent, accessible design following Schneiderman’s 8 Golden Rules of Interface Design.

## Schneiderman’s 8 Golden Rules in Action

1. **Consistency:** Unified color scheme, typography, and layout across all pages.
2. **Shortcuts:** Keyboard navigation and accessible links for power users.
3. **Informative Feedback:** Hover/focus states, clear error messages, and confirmation dialogs.
4. **Closure:** Clear navigation and feedback after every action.
5. **Simple Error Handling:** Friendly error pages and messages.
6. **Easy Reversal:** "Back" and "Return to Homepage" links on all pages.
7. **Internal Locus of Control:** Users always know where they are and can navigate freely.
8. **Reduce Memory Load:** Information is grouped and presented clearly; no hidden steps.

## Getting Started

### Prerequisites

- Go 1.18+ installed
- Internet connection (for API data)

### Installation

1. **Clone the repository:**
    ```sh
    git clone https://github.com/yourusername/groupie-tracker.git
    cd groupie-tracker
    ```

2. **Install dependencies:**
    ```sh
    go mod tidy
    ```

3. **Run the server:**
    ```sh
    go run main.go
    ```

4. **Open your browser:**
    ```
    http://localhost:8080
    ```

## Project Structure

```
groupie-tracker/
├── data/           # Data models and API logic
├── handlers/       # HTTP handlers
├── static/         # CSS and static assets
│   ├── style.css
│   ├── artist.css
│   └── error.css
├── templates/      # HTML templates
│   ├── index.html
│   ├── artist.html
│   └── error.html
├── utils/          # Utility functions
├── main.go         # Entry point
└── README.md
```

## Customization

- **Styling:** Edit files in `static/` to change the look and feel.
- **Templates:** Modify `templates/` for layout changes.
- **API:** Update `utils/` and `data/` for different data sources.

## License

MIT License

---

**Enjoy exploring music artists with Groupie Tracker!**
