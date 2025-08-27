# BalanceV2 - Personal Finance Management Application

A modern, cross-platform personal finance management application built with Go and Fyne GUI framework. Manage your accounts, track transactions, and monitor your financial health with an intuitive desktop interface.

## 🚀 Features

### Core Functionality
- **User Authentication**: Secure login system with admin and user roles
- **Account Management**: Create and manage multiple financial accounts
- **Transaction Tracking**: Record deposits, withdrawals, and transfers
- **Real-time Dashboard**: Visual overview of your financial status
- **Budget Monitoring**: Set and track daily/monthly spending limits
- **Financial Analytics**: Monthly income/expense tracking and net flow analysis

### User Interface
- **Cross-platform**: Built with Fyne for Windows, macOS, and Linux
- **Responsive Design**: Clean, modern interface with real-time updates
- **Visual Feedback**: Color-coded balances and progress indicators
- **Alert System**: Notifications for budget limit exceedances

## 📦 Technology Stack

- **Backend**: Go 1.24.6
- **GUI Framework**: Fyne v2.6.2
- **Database**: SQLite with modernc.org/sqlite driver
- **Security**: bcrypt password hashing
- **Packaging**: Cross-platform executable builds

## 🛠️ Installation

### Prerequisites
- Go 1.24.6 or later
- Git

### Building from Source

1. **Clone the repository**:
   ```bash
   git clone <repository-url>
   cd balancev2
   ```

2. **Install dependencies**:
   ```bash
   go mod download
   ```

3. **Build the application**:
   ```bash
   go build -o balance
   ```

4. **Run the application**:
   ```bash
   ./balance
   ```

### First Run Setup
On first launch, the application will:
- Create a SQLite database file (`finance.db`)
- Set up all necessary database tables
- Create a default admin user:
  - Username: `admin`
  - Password: `password`

**⚠️ Security Note**: Change the default admin password immediately after first login!

## 🏗️ Project Structure

```
balancev2/
├── main.go                 # Application entry point
├── app/
│   └── app.go             # Main application logic and state management
├── auth/
│   └── auth.go            # Authentication middleware and utilities
├── db/
│   ├── database.go        # Database initialization and setup
│   ├── user_repo.go       # User data operations
│   ├── account_repo.go    # Account data operations
│   └── transaction_repo.go # Transaction data operations
├── models/
│   └── models.go          # Data models (User, Account, Transaction)
├── ui/
│   ├── main_window.go     # Main application window
│   ├── auth_screen.go     # Login/authentication UI
│   ├── dashboard.go       # Dashboard with financial overview
│   ├── accounts.go        # Account management UI
│   ├── transactions.go    # Transaction management UI
│   └── users.go          # User management UI (admin only)
├── utils/
│   └── password.go        # Password hashing utilities
└── go.mod                 # Go module dependencies
```

## 🔧 Configuration

The application uses a SQLite database (`finance.db`) that is automatically created in the application directory. No additional configuration is required for basic usage.

### Environment Variables
- No environment variables are currently required
- Database path is hardcoded to `finance.db` in the application directory

## 👥 User Management

### User Roles
- **Admin**: Full access to all features, including user management
- **User**: Standard access to personal accounts and transactions

### Default Users
- **Admin**: username `admin`, password `password` (change after first login)
- Regular users can be created by admin users through the UI

## 💰 Account Types & Features

### Account Properties
- **Name**: Custom account identifier
- **Currency**: Currency type for the account
- **Balance**: Current account balance
- **Daily Limit**: Maximum daily spending limit
- **Monthly Limit**: Maximum monthly spending limit

### Transaction Types
- **Deposit**: Adding funds to an account
- **Withdrawal**: Removing funds from an account
- **Send**: Transferring funds to another account
- **Receive**: Receiving funds from another account

## 📊 Dashboard Features

### Real-time Monitoring
- **Accounts Overview**: Visual display of all accounts with current balances
- **Recent Activity**: Last 10 transactions with timestamps and notes
- **Monthly Snapshot**: Income vs expenses analysis for current month
- **Alerts**: Notifications for accounts approaching spending limits

### Visual Indicators
- Green text for positive balances and income
- Red text for negative balances and expenses
- Progress bars for budget limit tracking
- Warning alerts for accounts exceeding 80% of limits

## 🔒 Security

- Passwords are hashed using bcrypt before storage
- SQL injection protection through parameterized queries
- Role-based access control for sensitive operations
- Local database storage (no external data transmission)

## 🚀 Usage

1. **Login**: Start the application and log in with your credentials
2. **Dashboard**: View your financial overview on the main dashboard
3. **Manage Accounts**: Create and configure your financial accounts
4. **Record Transactions**: Add new transactions as they occur
5. **Monitor Progress**: Use the dashboard to track spending against limits

## 🐛 Troubleshooting

### Common Issues

**Database Errors**:
- Ensure write permissions in the application directory
- Delete `finance.db` to reset the application (will lose all data)

**Build Issues**:
- Ensure Go 1.24.6+ is installed
- Run `go mod tidy` to clean up dependencies

**UI Rendering Issues**:
- Ensure your system meets Fyne's requirements for your platform

### Logging
Application logs are output to the console during operation. Check console output for any error messages.

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🆘 Support

For support and questions:
- Check the console output for error messages
- Ensure all dependencies are properly installed
- Verify file permissions in the application directory

---

**Note**: This is a personal finance management tool. Always maintain backups of your financial data and consider the security implications of storing financial information on your local machine.
