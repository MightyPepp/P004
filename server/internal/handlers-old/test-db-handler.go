package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
)

type getDataHandler struct {
	DBConn *pgx.Conn
}

func NewGetDataHandler(_DBConn *pgx.Conn) *getDataHandler {
	return &getDataHandler{
		DBConn: _DBConn,
	}
}

type getDataReq struct {
	Id int `json:"id"`
}

type getDataResp struct {
	Data string `json:"data"`
}

func (g *getDataHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req getDataReq
	var resp getDataResp
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		// Статус отдать
		return
	}

	err = g.DBConn.QueryRow(context.Background(), "select mydata from mytable where id = $1", req.Id).Scan(&resp.Data)
	if err != nil {
		log.Printf("Ошибка вызова к БД: %s", err)
		http.Error(w, "Ошибка запроса к БД", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("Ответ\n"))
	w.Write([]byte(resp.Data))
}
