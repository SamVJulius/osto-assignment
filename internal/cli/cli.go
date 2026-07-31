package cli

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/c-bata/go-prompt"
	"github.com/osto-assignment/internal/models"
	"github.com/osto-assignment/internal/service"
	"golang.org/x/term"
)

type AppCLI struct {
	authService service.AuthService
	mfaService  service.MFAService
	userService service.UserService
	session     *models.Session
	user        *models.User
}

func NewAppCLI(authService service.AuthService, mfaService service.MFAService, userService service.UserService) *AppCLI {
	return &AppCLI{
		authService: authService,
		mfaService:  mfaService,
		userService: userService,
	}
}

func (c *AppCLI) Run() {
	fmt.Println("Welcome to Osto Assignment CLI")
	fmt.Println("Type 'help' to see available commands or 'exit' to quit.")

	p := prompt.New(
		c.executor,
		c.completer,
		prompt.OptionPrefix("osto> "),
		prompt.OptionTitle("Osto CLI Login System"),
	)
	p.Run()
}

func (c *AppCLI) completer(d prompt.Document) []prompt.Suggest {
	var suggestions []prompt.Suggest

	if c.session == nil {
		suggestions = []prompt.Suggest{
			{Text: "register", Description: "Create a new user"},
			{Text: "login", Description: "Login with username/password (+ TOTP if enabled)"},
			{Text: "help", Description: "Show available commands"},
			{Text: "exit", Description: "Quit program"},
		}
	} else {
		suggestions = []prompt.Suggest{
			{Text: "whoami", Description: "Show current user details"},
			{Text: "enable-2fa", Description: "Enable TOTP-based MFA"},
			{Text: "disable-2fa", Description: "Disable MFA"},
			{Text: "logout", Description: "End session"},
			{Text: "help", Description: "Show available commands"},
		}
	}

	return prompt.FilterHasPrefix(suggestions, d.GetWordBeforeCursor(), true)
}

func (c *AppCLI) executor(in string) {
	in = strings.TrimSpace(in)
	if in == "" {
		return
	}

	args := strings.Fields(in)
	command := args[0]

	// Check session validity if logged in
	if c.session != nil {
		user, err := c.authService.ValidateSession(c.session.SessionToken)
		if err != nil {
			fmt.Println("\x1b[31mSession expired or invalid. Please login again.\x1b[0m")
			c.session = nil
			c.user = nil
			if command != "login" && command != "register" && command != "exit" && command != "help" {
				return
			}
		} else {
			c.user = user
		}
	}

	if c.session == nil {
		switch command {
		case "register":
			c.handleRegister()
		case "login":
			c.handleLogin()
		case "help":
			c.showHelpBeforeLogin()
		case "exit":
			fmt.Println("Goodbye!")
			os.Exit(0)
		default:
			fmt.Println("\x1b[31mUnknown command. Type 'help' to see available commands.\x1b[0m")
		}
	} else {
		switch command {
		case "whoami":
			c.handleWhoami()
		case "enable-2fa":
			c.handleEnable2FA()
		case "disable-2fa":
			c.handleDisable2FA()
		case "logout":
			c.handleLogout()
		case "help":
			c.showHelpAfterLogin()
		default:
			fmt.Println("\x1b[31mUnknown command. Type 'help' to see available commands.\x1b[0m")
		}
	}
}

func (c *AppCLI) readPassword() (string, error) {
	passwordBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		return "", err
	}
	fmt.Println()
	return string(passwordBytes), nil
}

func (c *AppCLI) handleRegister() {
	fmt.Print("Username: ")
	var username string
	fmt.Scanln(&username)
	if username == "" {
		fmt.Println("\x1b[31mUsername cannot be empty.\x1b[0m")
		return
	}

	fmt.Print("Password: ")
	password, err := c.readPassword()
	if err != nil {
		fmt.Println("\x1b[31mError reading password.\x1b[0m")
		return
	}

	user, err := c.authService.Register(username, password)
	if err != nil {
		slog.Error("Registration failed", "error", err)
		fmt.Printf("\x1b[31mRegistration failed: %v\x1b[0m\n", err)
		return
	}

	slog.Info("User registered successfully", "username", user.Username)
	fmt.Println("\x1b[32mRegistration successful! You can now login.\x1b[0m")
}

func (c *AppCLI) handleLogin() {
	fmt.Print("Username: ")
	var username string
	fmt.Scanln(&username)
	if username == "" {
		fmt.Println("\x1b[31mUsername cannot be empty.\x1b[0m")
		return
	}

	fmt.Print("Password: ")
	password, err := c.readPassword()
	if err != nil {
		fmt.Println("\x1b[31mError reading password.\x1b[0m")
		return
	}

	var totpCode string
	
	// We first check if MFA is enabled for this user. If it is, prompt for TOTP.
	user, err := c.userService.GetByUsername(username)
	if err == nil && user.MFAEnabled {
		fmt.Print("TOTP Code: ")
		fmt.Scanln(&totpCode)
	}

	session, err := c.authService.Login(username, password, totpCode)
	if err != nil {
		slog.Error("Login failed", "username", username, "error", err)
		fmt.Printf("\x1b[31mLogin failed: %v\x1b[0m\n", err)
		return
	}

	c.session = session
	c.user, _ = c.userService.GetByID(session.UserID)

	slog.Info("User logged in successfully", "username", username)
	fmt.Println("\x1b[32mLogin successful!\x1b[0m")
	c.displayUserDetails()
}

func (c *AppCLI) handleWhoami() {
	c.displayUserDetails()
}

func (c *AppCLI) handleEnable2FA() {
	if c.user.MFAEnabled {
		fmt.Println("\x1b[33mMFA is already enabled.\x1b[0m")
		return
	}

	secret, err := c.mfaService.GenerateSecret(c.user.Username)
	if err != nil {
		slog.Error("Failed to generate MFA secret", "error", err)
		fmt.Println("\x1b[31mFailed to generate MFA secret.\x1b[0m")
		return
	}

	fmt.Printf("\x1b[32mYour TOTP Secret is: %s\x1b[0m\n", secret)
	fmt.Println("Please configure your Google Authenticator and enter the code to confirm.")

	fmt.Print("TOTP Code: ")
	var totpCode string
	fmt.Scanln(&totpCode)

	if err := c.mfaService.EnableMFA(c.user.ID, secret, totpCode); err != nil {
		slog.Error("Failed to enable MFA", "error", err)
		fmt.Printf("\x1b[31mFailed to enable MFA: %v\x1b[0m\n", err)
		return
	}

	c.user.MFAEnabled = true
	slog.Info("MFA enabled", "username", c.user.Username)
	fmt.Println("\x1b[32mMFA enabled successfully!\x1b[0m")
}

func (c *AppCLI) handleDisable2FA() {
	if !c.user.MFAEnabled {
		fmt.Println("\x1b[33mMFA is not enabled.\x1b[0m")
		return
	}

	fmt.Print("Are you sure you want to disable MFA? (y/n): ")
	var confirm string
	fmt.Scanln(&confirm)
	if strings.ToLower(confirm) != "y" {
		return
	}

	if err := c.mfaService.DisableMFA(c.user.ID); err != nil {
		slog.Error("Failed to disable MFA", "error", err)
		fmt.Printf("\x1b[31mFailed to disable MFA: %v\x1b[0m\n", err)
		return
	}

	c.user.MFAEnabled = false
	slog.Info("MFA disabled", "username", c.user.Username)
	fmt.Println("\x1b[32mMFA disabled successfully!\x1b[0m")
}

func (c *AppCLI) handleLogout() {
	if err := c.authService.Logout(c.session.SessionToken); err != nil {
		slog.Error("Logout failed", "error", err)
		fmt.Printf("\x1b[31mLogout failed: %v\x1b[0m\n", err)
		return
	}

	slog.Info("User logged out", "username", c.user.Username)
	c.session = nil
	c.user = nil
	fmt.Println("\x1b[32mLogged out successfully.\x1b[0m")
}

func (c *AppCLI) displayUserDetails() {
	mfaStatus := "Disabled"
	if c.user.MFAEnabled {
		mfaStatus = "Enabled"
	}

	lastLoginStr := "N/A"
	if c.user.LastLogin != nil {
		lastLoginStr = c.user.LastLogin.Format(time.RFC1123)
	}

	fmt.Println("\n--- User Details ---")
	fmt.Printf("Username:          %s\n", c.user.Username)
	fmt.Printf("Registration Date: %s\n", c.user.CreatedAt.Format(time.RFC1123))
	fmt.Printf("MFA Status:        %s\n", mfaStatus)
	fmt.Printf("Session Expire At: %s\n", c.session.ExpiresAt.Format(time.RFC1123))
	fmt.Printf("Last Login:        %s\n", lastLoginStr)
	fmt.Println("--------------------")
}

func (c *AppCLI) showHelpBeforeLogin() {
	fmt.Println("Available commands:")
	fmt.Println("  register - Create a new user")
	fmt.Println("  login    - Login with username/password (+ TOTP if enabled)")
	fmt.Println("  help     - Show available commands")
	fmt.Println("  exit     - Quit program")
}

func (c *AppCLI) showHelpAfterLogin() {
	fmt.Println("Available commands:")
	fmt.Println("  whoami      - Show current user details")
	fmt.Println("  enable-2fa  - Enable TOTP-based MFA")
	fmt.Println("  disable-2fa - Disable MFA")
	fmt.Println("  logout      - End session")
	fmt.Println("  help        - Show available commands")
}
