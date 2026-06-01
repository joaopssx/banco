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

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

const maxAttempts = 3
const tempoInativo = 2 * time.Minute

const (
	corReset = "\033[0m"
	corVermelho = "\033[31m"
	corVerde = "\033[32m"
)

var bloqueios = []time.Duration{
	10 * time.Second,
	30 * time.Second,
	2 * time.Minute,
	10 * time.Minute,
}

func tempoBloqueio(nivel int) time.Duration {
	if nivel >= len(bloqueios) {
		return bloqueios[len(bloqueios)-1]
	}
	return bloqueios[nivel]
}

func leTexto(reader *bufio.Reader) string {
	ch := make(chan string)
	go func() {
		str, _ := reader.ReadString('\n')
		ch <- strings.TrimSpace(str)
	}()

	select {
	case str := <-ch:
		return str
	case <-time.After(tempoInativo):
		fmt.Println("\ntempo limite excedido, saindo...")
		os.Exit(0)
		return ""
	}
}

func leSenha(prompt string) string {
	fmt.Print(prompt)
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		reader := bufio.NewReader(os.Stdin)
		return leTexto(reader)
	}

	ch := make(chan string)
	go func() {
		var pwd []byte
		b := make([]byte, 1)
		for {
			n, err := os.Stdin.Read(b)
			if err != nil || n == 0 {
				break
			}
			if b[0] == '\r' || b[0] == '\n' {
				break
			}
			if b[0] == 8 || b[0] == 127 {
				if len(pwd) > 0 {
					pwd = pwd[:len(pwd)-1]
					fmt.Print("\b \b")
				}
				continue
			}
			if b[0] == 3 || b[0] == 4 {
				os.Exit(0)
			}
			pwd = append(pwd, b[0])
			fmt.Print("*")
		}
		ch <- string(pwd)
	}()

	select {
	case p := <-ch:
		term.Restore(fd, oldState)
		fmt.Print("\r\n")
		return p
	case <-time.After(tempoInativo):
		term.Restore(fd, oldState)
		fmt.Print("\r\ntempo limite excedido, saindo...\r\n")
		os.Exit(0)
		return ""
	}
}

func checaSenha(senha string) error {
	if len(senha) < 6 {
		return fmt.Errorf("senha muito curta (min 6)")
	}
	if senha == "123456" || senha == "12345678" || senha == "000000" || senha == "111111" {
		return fmt.Errorf("senha muito fraca")
	}
	for _, c := range senha {
		if c < '0' || c > '9' {
			return fmt.Errorf("use apenas numeros na senha")
		}
	}
	return nil
}

func Start() {
	contas, err := db.InitDB()
	if err != nil {
		fmt.Printf("erro ao iniciar bd: %v\n", err)
		return
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n--- banco ---")
		fmt.Println("1. entrar")
		fmt.Println("2. criar conta")
		fmt.Println("3. listar contas")
		fmt.Println("4. sair")
		fmt.Print("opcao: ")

		op := leTexto(reader)

		switch op {
		case "1":
			login(contas, reader)
		case "2":
			criarConta(contas, reader)
		case "3":
			listarContas(contas)
		case "4":
			fmt.Println("falou!")
			return
		default:
			fmt.Println("opcao invalida")
		}
	}
}

func listarContas(contas map[string]*models.Account) {
	fmt.Println("\ncontas cadastradas:")
	if len(contas) == 0 {
		fmt.Println("nada por aqui.")
		return
	}
	for user := range contas {
		fmt.Printf("- %s\n", user)
	}
}

func criarConta(contas map[string]*models.Account, reader *bufio.Reader) {
	fmt.Print("\nnovo usuario: ")
	user := leTexto(reader)

	if user == "" {
		fmt.Println("usuario invalido")
		return
	}

	if _, jaExiste := contas[user]; jaExiste {
		fmt.Println("usuario ja existe")
		return
	}

	senha := leSenha("nova senha: ")

	if err := checaSenha(senha); err != nil {
		fmt.Printf("erro: %v\n", err)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("erro ao gerar hash")
		return
	}

	contas[user] = &models.Account{
		Username:     user,
		PasswordHash: string(hash),
		Balance:      0.0,
	}

	db.SaveDB(contas)
	fmt.Println("conta criada!")
}

func login(contas map[string]*models.Account, reader *bufio.Reader) {
	fmt.Print("\nusuario: ")
	user := leTexto(reader)

	conta, achou := contas[user]
	if !achou {
		leSenha("senha: ")
		fmt.Println("credenciais invalidas")
		return
	}

	if time.Now().Before(conta.BlockedUntil) {
		falta := time.Until(conta.BlockedUntil).Round(time.Second)
		fmt.Printf("bloqueado. tente em %v\n", falta)
		return
	}

	senha := leSenha("senha: ")

	err := bcrypt.CompareHashAndPassword([]byte(conta.PasswordHash), []byte(senha))
	if err != nil {
		conta.IncorrectAttempts++
		resto := maxAttempts - conta.IncorrectAttempts
		if resto > 0 {
			fmt.Printf("senha errada. %d tentativas sobrando\n", resto)
		} else {
			duracao := tempoBloqueio(conta.BlockLevel)
			conta.BlockedUntil = time.Now().Add(duracao)
			conta.IncorrectAttempts = 0
			conta.BlockLevel++
			fmt.Printf("conta bloqueada por %v.\n", duracao)
		}
		db.SaveDB(contas)
		return
	}

	conta.IncorrectAttempts = 0
	conta.BlockLevel = 0
	db.SaveDB(contas)
	menuConta(conta, contas, reader)
}

func menuConta(conta *models.Account, contas map[string]*models.Account, reader *bufio.Reader) {
	for {
		fmt.Println("\n-- menu --")
		fmt.Println("1. saldo")
		fmt.Println("2. depositar")
		fmt.Println("3. sacar")
		fmt.Println("4. extrato")
		fmt.Println("5. sair")
		fmt.Print("opcao: ")

		op := leTexto(reader)

		switch op {
		case "1":
			fmt.Printf("\nuser: %s\n", conta.Username)
			fmt.Printf("saldo: r$ %.2f\n", conta.Balance)
		case "2":
			fmt.Print("\nvalor deposito: r$ ")
			valStr := leTexto(reader)
			valStr = strings.ReplaceAll(valStr, ",", ".")
			val, err := strconv.ParseFloat(valStr, 64)
			if err != nil {
				fmt.Println("valor invalido")
				continue
			}
			if err = services.Deposit(conta, val); err != nil {
				fmt.Println(err)
			} else {
				db.SaveDB(contas)
				fmt.Printf("%sdeposito ok!%s\n", corVerde, corReset)
			}
		case "3":
			fmt.Print("\nvalor saque: r$ ")
			valStr := leTexto(reader)
			valStr = strings.ReplaceAll(valStr, ",", ".")
			val, err := strconv.ParseFloat(valStr, 64)
			if err != nil {
				fmt.Println("valor invalido")
				continue
			}
			if err = services.Withdraw(conta, val); err != nil {
				fmt.Println(err)
			} else {
				db.SaveDB(contas)
				fmt.Printf("%ssaque ok!%s\n", corVermelho, corReset)
			}
		case "4":
			fmt.Println("\n1. tudo")
			fmt.Println("2. ultimos 7 dias")
			fmt.Print("opcao: ")
			optExtrato := leTexto(reader)

			agora := time.Now()
			var filtrado []models.Transaction

			for _, op := range conta.History {
				if optExtrato == "2" {
					if agora.Sub(op.Date) <= 7*24*time.Hour {
						filtrado = append(filtrado, op)
					}
				} else {
					filtrado = append(filtrado, op)
				}
			}

			if len(filtrado) == 0 {
				fmt.Println("nada no extrato")
			} else {
				for _, op := range filtrado {
					dataStr := op.Date.Format("02/01/2006 15:04:05")
					if op.Type == "deposit" {
						fmt.Printf("[%s] %s%s%s\n", dataStr, corVerde, op.Description, corReset)
					} else {
						fmt.Printf("[%s] %s%s%s\n", dataStr, corVermelho, op.Description, corReset)
					}
				}
			}
			fmt.Printf("\ndepositos: %d\n", conta.DepositCount)
			fmt.Printf("saques: %d\n", conta.WithdrawCount)
		case "5":
			fmt.Println("saindo da conta...")
			return
		default:
			fmt.Println("opcao invalida")
		}
	}
}
