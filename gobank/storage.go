package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

type Storage interface {
	CreateAccount(*Account) error
	DeleteAccount(int) error
	UpdateAccount(*Account) error
	GetAccounts() ([]*Account, error)
	GetAccountByID(int) (*Account, error)
	GetAccountByNumber(int) (*Account, error)
}

type PostGresStore struct {
	db *sql.DB
}

func newPostGresStore() (*PostGresStore, error) {
	connStr := "user=postgres dbname=postgres password=gobank sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &PostGresStore{
		db: db,
	}, nil
}

func (s *PostGresStore) Init() error {
	return s.CreateAccountTable()
}

func (s *PostGresStore) CreateAccountTable() error {
	query := `
CREATE TABLE IF NOT EXISTS account (
	id SERIAL PRIMARY KEY,
	first_name VARCHAR(100) NOT NULL,
	last_name VARCHAR(100) NOT NULL,
	number BIGINT NOT NULL,
	encrypted_password varchar(90),
	balance BIGINT NOT NULL DEFAULT 0,
	created_at TIMESTAMP
);`
	_, err := s.db.Exec(query)
	return err
}

func (s *PostGresStore) CreateAccount(acc *Account) error {
	query := `insert into account
	(first_name, last_name,number,encrypted_password, balance,created_at)
	values($1,$2,$3,$4,$5,$6)`
	resp, err := s.db.Query(query, acc.FirstName, acc.LastName, acc.Number, acc.EncryptedPassword, acc.Balance, acc.CreatedAt)
	if err != nil {
		return err
	}
	fmt.Println("+v\n", resp)
	return nil
}

func (s *PostGresStore) UpdateAccount(*Account) error {
	return nil
}

func (s *PostGresStore) DeleteAccount(id int) error {
	result, err := s.db.Exec("DELETE FROM account WHERE id = $1", id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no account found with id %d", id)
	}

	return nil
}
func (s *PostGresStore) GetAccountByNumber(number int) (*Account, error) {
	rows, err := s.db.Query("select *from account where number = $1", number)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		return ScanIntoAccount(rows)
	}
	return nil, fmt.Errorf("account with number [%d] not found", number)
}

func (s *PostGresStore) GetAccountByID(id int) (*Account, error) {
	rows, err := s.db.Query("select *from account where id = $1", id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		return ScanIntoAccount(rows)
	}
	return nil, fmt.Errorf("account %d not found", id)
}

func (s *PostGresStore) GetAccounts() ([]*Account, error) {
	rows, err := s.db.Query("select * from account")
	if err != nil {
		return nil, err
	}
	accounts := []*Account{}
	for rows.Next() {
		account, err := ScanIntoAccount(rows)

		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}
	return accounts, nil
}

func ScanIntoAccount(rows *sql.Rows) (*Account, error) {
	account := new(Account)
	err := rows.Scan(
		&account.ID,
		&account.FirstName,
		&account.LastName,
		&account.Number,
		&account.EncryptedPassword,
		&account.Balance,
		&account.CreatedAt)

	return account, err
}
