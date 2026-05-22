package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

// Описание структуры заказа
type Order struct {
	ID       int
	Customer string
	Products string
	Total    float64
	Status   string
}

// Создание и инициализация таблиц ISP
type RepositoryInitializer interface {
	InitSchema() error
}

// Отвечает за запись данных ISP
type RepositoryWriter interface {
	SaveOrder(customer string, products []string, total float64) error
}

// пределяет контракт для отправки уведомлений DIP LSP
type Notifier interface {
	Send(customer string)
}

// Управление работой с SQLite SRP
type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

func (r *SQLiteRepository) InitSchema() error {
	_, err := r.db.Exec(`
    CREATE TABLE IF NOT EXISTS orders (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        customer TEXT NOT NULL,
        products TEXT NOT NULL,
        total REAL NOT NULL,
        status TEXT NOT NULL
    )`)
	return err
}

func (r *SQLiteRepository) SaveOrder(customer string, products []string, total float64) error {
	_, err := r.db.Exec(
		"INSERT INTO orders (customer, products, total, status) VALUES (?, ?, ?, ?)",
		customer, fmt.Sprintf("%v", products), total, "pending",
	)
	return err
}

// Реализует интерфейс Notifier для Email-оповещений
type EmailSender struct{}

func (e *EmailSender) Send(customer string) {
	fmt.Printf("[Email] Уведомление отправлено клиенту %s\n", customer)
}

// Реализует интерфейс Notifier для SMS-оповещений
type SMSSender struct{}

func (s *SMSSender) Send(customer string) {
	fmt.Printf("[SMS] Уведомление отправлено клиенту %s\n", customer)
}

// Зависит от абстракций DIP
type OrderService struct {
	repo     RepositoryWriter
	notifier Notifier
}

func NewOrderService(repo RepositoryWriter, notifier Notifier) *OrderService {
	return &OrderService{
		repo:     repo,
		notifier: notifier,
	}
}

func (s *OrderService) CreateOrder(customer string, products []string, total float64) error {
	err := s.repo.SaveOrder(customer, products, total)
	if err != nil {
		return err
	}
	s.notifier.Send(customer)
	return nil
}

func main() {
	db, err := sql.Open("sqlite3", "orders.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Инициализация репозитория
	repo := NewSQLiteRepository(db)
	err = repo.InitSchema()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("--- Тест с EmailSender ---")
	emailSender := &EmailSender{}
	orderServiceWithEmail := NewOrderService(repo, emailSender)

	err = orderServiceWithEmail.CreateOrder("Иван", []string{"apple", "banana"}, 10.5)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n--- Тест с SMSSender ---")
	smsSender := &SMSSender{}
	orderServiceWithSMS := NewOrderService(repo, smsSender)

	err = orderServiceWithSMS.CreateOrder("Мария", []string{"orange"}, 5.2)
	if err != nil {
		log.Fatal(err)
	}
}
