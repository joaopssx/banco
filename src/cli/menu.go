package cli

import (
	"banco/src/db"
	"banco/src/models"
	"banco/src/services"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const maxAttempts = 3
const blockDuration = 10 * time.Second

func Start() {
	accounts, err := db.InitDB()
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao inicializar banco de dados: %v\n", err)
		return
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nsistema bancario")
		fmt.Println("1. entrar")
		fmt.Println("2. criar conta")
		fmt.Println("3. sair")
		fmt.Print("opcao: ")

		optionStr, _ := reader.ReadString('\n')
		optionStr = strings.TrimSpace(optionStr)

		switch optionStr {
		case "1":
			login(accounts, reader)
		case "2":
			createAccount(accounts, reader)
		case "3":
			fmt.Println("saindo...")
			return
		default:
			fmt.Fprintf(os.Stderr, "opcao invalida.\n")
		}
	}
}

func createAccount(accounts map[string]*models.Account, reader *bufio.Reader) {
	fmt.Print("\nnovo usuario: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	if username == "" {
		fmt.Fprintf(os.Stderr, "usuario nao pode ser vazio.\n")
		return
	}

	if _, exists := accounts[username]; exists {
		fmt.Fprintf(os.Stderr, "usuario ja existe.\n")
		return
	}

	fmt.Print("nova senha: ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	if password == "" {
		fmt.Fprintf(os.Stderr, "senha nao pode ser vazia.\n")
		return
	}

	accounts[username] = &models.Account{
		Username: username,
		Password: password,
		Balance:  0.0,
	}

	db.SaveDB(accounts)
	fmt.Println("conta criada com sucesso.")
}

func login(accounts map[string]*models.Account, reader *bufio.Reader) {
	fmt.Print("\nusuario: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Print("senha: ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	account, exists := accounts[username]
	if !exists {
		fmt.Fprintf(os.Stderr, "usuario ou senha incorretos.\n")
		return
	}

	if time.Now().Before(account.BlockedUntil) {
		remainingTime := time.Until(account.BlockedUntil).Round(time.Second)
		fmt.Fprintf(os.Stderr, "conta bloqueada. tente novamente em %v.\n", remainingTime)
		return
	}

	if account.Password != password {
		account.IncorrectAttempts++
		remaining := maxAttempts - account.IncorrectAttempts
		if remaining > 0 {
			fmt.Fprintf(os.Stderr, "usuario ou senha incorretos. tentativas restantes: %d\n", remaining)
		} else {
			account.BlockedUntil = time.Now().Add(blockDuration)
			account.IncorrectAttempts = 0
			fmt.Fprintf(os.Stderr, "limite de tentativas atingido. conta bloqueada por %v.\n", blockDuration)
		}
		db.SaveDB(accounts)
		return
	}

	account.IncorrectAttempts = 0
	db.SaveDB(accounts)
	showMenu(account, accounts, reader)
}

func showMenu(account *models.Account, accounts map[string]*models.Account, reader *bufio.Reader) {
	for {
		fmt.Println("\nmenu da conta")
		fmt.Println("1. consultar saldo")
		fmt.Println("2. depositar dinheiro")
		fmt.Println("3. sacar dinheiro")
		fmt.Println("4. historico de operacoes")
		fmt.Println("5. sair da conta")
		fmt.Print("opcao: ")

		optionStr, _ := reader.ReadString('\n')
		optionStr = strings.TrimSpace(optionStr)

		switch optionStr {
		case "1":
			fmt.Printf("\nusuario: %s\n", account.Username)
			fmt.Printf("saldo atual: r$ %.2f\n", account.Balance)
		case "2":
			fmt.Print("\nvalor do deposito: r$ ")
			amountStr, _ := reader.ReadString('\n')
			amountStr = strings.TrimSpace(amountStr)
			amountStr = strings.ReplaceAll(amountStr, ",", ".")
			amount, err := strconv.ParseFloat(amountStr, 64)
			if err != nil {
				fmt.Fprintf(os.Stderr, "valor invalido.\n")
				continue
			}
			err = services.Deposit(account, amount)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
			} else {
				db.SaveDB(accounts)
				fmt.Println("deposito realizado com sucesso.")
			}
		case "3":
			fmt.Print("\nvalor do saque: r$ ")
			amountStr, _ := reader.ReadString('\n')
			amountStr = strings.TrimSpace(amountStr)
			amountStr = strings.ReplaceAll(amountStr, ",", ".")
			amount, err := strconv.ParseFloat(amountStr, 64)
			if err != nil {
				fmt.Fprintf(os.Stderr, "valor invalido.\n")
				continue
			}
			err = services.Withdraw(account, amount)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
			} else {
				db.SaveDB(accounts)
				fmt.Println("saque realizado com sucesso.")
			}
		case "4":
			fmt.Println("\nhistorico")
			if len(account.History) == 0 {
				fmt.Println("nenhuma operacao realizada.")
			} else {
				for _, op := range account.History {
					fmt.Println(op)
				}
			}
			fmt.Printf("\ntotal de depositos: %d\n", account.DepositCount)
			fmt.Printf("total de saques: %d\n", account.WithdrawCount)
		case "5":
			fmt.Println("\nsaindo da conta...")
			return
		default:
			fmt.Fprintf(os.Stderr, "opcao invalida.\n")
		}
	}
}
