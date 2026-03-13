PROJECT CLI

A GoLang Command-Line Interface (CLI) application for managing users, products, transactions, and reports.
The application allows users to register/login, manage products, track transactions, and generate reports directly from the command line.

===============================================================

FEATURES:

- User authentication: Login and Register
- Create, Read, Update, Delete (CRUD) operations for products
- Favorite products management
- Transaction creation and management
- Stock, transaction, and user reports

===============================================================

TECHNOLOGIES:

- Programming Language: GoLang
- Database: MySQL
- Dependency Management: Go Modules
- Environment Configuration: .env files
- Command-Line Interface (CLI)

===============================================================

INSTALLATION:

1. Clone the repository:
git clone https://github.com/yourusername/pairing-cli.git
cd pairing-cli

2. Install dependencies:
go mod tidy

3. Configure environment variables in ".env" file:
- DB_USER
- DB_PASS
- DB_HOST
- DB_PORT
- DB_NAME

4. Run the application:
go run main.go

===============================================================

USAGE:

- On launch, choose from the Login/Register menu.
- After login, access the Dashboard to:
  - List, Add, Delete, Edit products
  - Favorite products
  - Create transactions
  - Generate stock, transaction, and user reports

===============================================================

PROJECT STRUCTURE:

cli/                - CLI menus and handlers
handler/            - Logic for authentication, products, transactions, and reports
main.go             - Application entry point
go.mod              - Go Modules dependencies
.env                - Environment variables

===============================================================

CONTRIBUTING:

- Fork the repository and submit pull requests
- Follow Go formatting and best practices
- Write clean, readable, and well-commented code

===============================================================

LICENSE:

MIT License

===============================================================