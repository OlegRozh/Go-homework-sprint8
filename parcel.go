package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	// реализуйте добавление строки в таблицу parcel, используйте данные из переменной p
	res := `INSERT INTO parcel (client, status, address, created_at) VALUES ($1, $2, $3, $4) RETURNING number`
	row := s.db.QueryRow(res, p.Client, p.Status, p.Address, p.CreatedAt)
	var number int
	err := row.Scan(&number)
	if err != nil {
		return 0, err
	}
	// верните идентификатор последней добавленной записи
	return number, nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка
	res := `SELECT number, client, status, address, created_at FROM parcel WHERE number = $1`
	// заполните объект Parcel данными из таблицы
	p := Parcel{}
	err := s.db.QueryRow(res, number).Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return Parcel{}, err
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк
	query := `SELECT number, client, status, address, created_at FROM parcel WHERE client = $1`
	rows, err := s.db.Query(query, client)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса к БД: %w", err)
	}
	defer rows.Close()
	// заполните срез Parcel данными из таблицы
	var res []Parcel
	for rows.Next() {
		p := Parcel{}
		err = rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования строки: %w", err)
		}
		res = append(res, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при итерации по результатам: %w", err)
	}
	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	if status == "" {
		return fmt.Errorf("статус не может быть пустым")
	}
	res := `UPDATE parcel SET status = $1 WHERE number = $2`
	result, err := s.db.Exec(res, status, number)
	if err != nil {
		return fmt.Errorf("ошибка обновления статуса посылки %d: %w", number, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("посылка с номером %d не найдена", number)
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered
	res := `UPDATE parcel SET address = $1 WHERE number = $2 AND status = 'registered'`
	if address == "" {
		return fmt.Errorf("адрес не может быть пустым")
	}
	result, err := s.db.Exec(res, address, number)
	if err != nil {
		return fmt.Errorf("ошибка обновления адреса: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка проверки затронутых строк: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("посылка с номером %d не найдена или её статус не registered", number)
	}
	return nil
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered
	res := `DELETE FROM parcel WHERE number = $1 AND status = 'registered'`
	result, err := s.db.Exec(res, number)
	if err != nil {
		return fmt.Errorf("ошибка выполнения запроса на удаление: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка проверки количества удалённых строк: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("посылка с номером %d не найдена или её статус не registered", number)
	}
	return nil
}
