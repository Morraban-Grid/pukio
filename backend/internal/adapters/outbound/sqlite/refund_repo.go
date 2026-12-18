package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type RefundRepository struct{ db *sql.DB }

func NewRefundRepository(db *sql.DB) *RefundRepository { return &RefundRepository{db: db} }

var _ application.RefundRepository = (*RefundRepository)(nil)

func (r *RefundRepository) Save(ctx context.Context, rf *domain.Refund) error {
	e := exec(ctx, r.db)
	res, err := e.ExecContext(ctx,
		`INSERT INTO refunds (number, sale_id, subtotal, tax, total, reason, restock, method, user_id, user_name, created_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		fmt.Sprintf("tmp-%d", time.Now().UnixNano()), rf.SaleID, rf.Subtotal, rf.Tax, rf.Total, rf.Reason,
		boolInt(rf.Restock), string(rf.Method), rf.UserID, rf.UserName, rf.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return err
	}
	if rf.ID, err = res.LastInsertId(); err != nil {
		return err
	}
	rf.Number = fmt.Sprintf("R-%s-%05d", rf.CreatedAt.Format("20060102"), rf.ID)
	if _, err := e.ExecContext(ctx, "UPDATE refunds SET number=? WHERE id=?", rf.Number, rf.ID); err != nil {
		return err
	}
	for _, it := range rf.Items {
		if _, err := e.ExecContext(ctx,
			`INSERT INTO refund_items (refund_id, sale_item_id, product_id, sku, name, quantity, subtotal, tax)
			 VALUES (?,?,?,?,?,?,?,?)`,
			rf.ID, it.SaleItemID, it.ProductID, it.SKU, it.Name, it.Quantity, it.Subtotal, it.Tax); err != nil {
			return err
		}
	}
	return nil
}

func (r *RefundRepository) ListBySale(ctx context.Context, saleID int64) ([]domain.Refund, error) {
	m, err := r.ListBySales(ctx, []int64{saleID})
	if err != nil {
		return nil, err
	}
	return m[saleID], nil
}

func (r *RefundRepository) ListBySales(ctx context.Context, ids []int64) (map[int64][]domain.Refund, error) {
	out := map[int64][]domain.Refund{}
	if len(ids) == 0 {
		return out, nil
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	e := exec(ctx, r.db)

	rows, err := e.QueryContext(ctx,
		`SELECT id, number, sale_id, subtotal, tax, total, reason, restock, method, user_id, user_name, created_at
		 FROM refunds WHERE sale_id IN (`+marks+`) ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	byID := map[int64]*domain.Refund{}
	var order []int64
	for rows.Next() {
		var rf domain.Refund
		var restock int
		var method, created string
		if err := rows.Scan(&rf.ID, &rf.Number, &rf.SaleID, &rf.Subtotal, &rf.Tax, &rf.Total, &rf.Reason,
			&restock, &method, &rf.UserID, &rf.UserName, &created); err != nil {
			rows.Close()
			return nil, err
		}
		rf.Restock, rf.Method = restock == 1, domain.PaymentMethod(method)
		rf.CreatedAt, _ = time.Parse(time.RFC3339, created)
		byID[rf.ID] = &rf
		order = append(order, rf.ID)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if len(order) == 0 {
		return out, nil
	}

	rids := make([]any, len(order))
	for i, id := range order {
		rids[i] = id
	}
	irows, err := e.QueryContext(ctx,
		`SELECT refund_id, sale_item_id, product_id, sku, name, quantity, subtotal, tax
		 FROM refund_items WHERE refund_id IN (`+strings.TrimSuffix(strings.Repeat("?,", len(order)), ",")+`) ORDER BY id`, rids...)
	if err != nil {
		return nil, err
	}
	defer irows.Close()
	for irows.Next() {
		var rid int64
		var it domain.RefundItem
		if err := irows.Scan(&rid, &it.SaleItemID, &it.ProductID, &it.SKU, &it.Name, &it.Quantity, &it.Subtotal, &it.Tax); err != nil {
			return nil, err
		}
		byID[rid].Items = append(byID[rid].Items, it)
	}
	if err := irows.Err(); err != nil {
		return nil, err
	}
	for _, id := range order {
		rf := byID[id]
		out[rf.SaleID] = append(out[rf.SaleID], *rf)
	}
	return out, nil
}
