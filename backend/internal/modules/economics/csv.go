package economics

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"github.com/yusgsysh/sheep-manager/backend/ent/flock"
	"github.com/yusgsysh/sheep-manager/backend/ent/productionbatch"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
)

var transactionCSVHeader = []string{
	"type", "transaction_date", "category_code", "amount", "quantity", "quantity_unit",
	"unit_price", "description", "supplier", "buyer", "document_ref",
	"accounting_status", "payment_status", "payment_date",
	"sheep_code", "flock_name", "batch_code", "source_type", "source_id", "notes", "status",
}

// ImportTransactionsCSV imports cost and revenue rows. Valid rows are created
// through the normal service validation; invalid rows are reported by line.
func (s *Service) ImportTransactionsCSV(ctx context.Context, actorID, content string) (api.CSVImportResult, error) {
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(content, "\ufeff")))
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return api.CSVImportResult{}, &ValidationError{Fields: map[string]string{"csv": "CSV 需要包含表头行"}}
	}
	index := map[string]int{}
	for i, name := range header {
		index[strings.ToLower(strings.TrimSpace(name))] = i
	}
	for _, required := range []string{"type", "transaction_date", "category_code", "amount"} {
		if _, ok := index[required]; !ok {
			return api.CSVImportResult{}, &ValidationError{Fields: map[string]string{"csv": "CSV 缺少必填列 " + required}}
		}
	}
	sheepMap, err := s.sheepCodeMap(ctx)
	if err != nil {
		return api.CSVImportResult{}, err
	}
	flockMap, err := s.flockNameMap(ctx)
	if err != nil {
		return api.CSVImportResult{}, err
	}
	batchMap, err := s.batchCodeMap(ctx)
	if err != nil {
		return api.CSVImportResult{}, err
	}
	get := func(record []string, key string) string {
		i, ok := index[key]
		if !ok || i >= len(record) {
			return ""
		}
		return strings.TrimSpace(record[i])
	}
	result := api.CSVImportResult{Errors: []string{}}
	rows := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("第 %d 行：%v", rows+2, err))
			continue
		}
		rows++
		if rows > 2000 {
			result.Errors = append(result.Errors, "单次最多导入 2000 行")
			break
		}
		allEmpty := true
		for _, value := range record {
			if strings.TrimSpace(value) != "" {
				allEmpty = false
				break
			}
		}
		if allEmpty {
			continue
		}
		input := TransactionInput{
			Type:             strings.ToLower(get(record, "type")),
			TransactionDate:  get(record, "transaction_date"),
			Amount:           get(record, "amount"),
			Quantity:         get(record, "quantity"),
			QuantityUnit:     get(record, "quantity_unit"),
			UnitPrice:        get(record, "unit_price"),
			Description:      get(record, "description"),
			Notes:            get(record, "notes"),
			Supplier:         get(record, "supplier"),
			Buyer:            get(record, "buyer"),
			DocumentRef:      get(record, "document_ref"),
			AccountingStatus: get(record, "accounting_status"),
			PaymentStatus:    get(record, "payment_status"),
			PaymentDate:      get(record, "payment_date"),
			SourceType:       get(record, "source_type"),
			SourceID:         get(record, "source_id"),
		}
		category := get(record, "category_code")
		if input.Type == "revenue" {
			input.RevenueCategoryID = category
		} else {
			input.CostCategoryID = category
		}
		if code := get(record, "sheep_code"); code != "" {
			id, ok := sheepMap[code]
			if !ok {
				result.Errors = append(result.Errors, fmt.Sprintf("第 %d 行：羊只编号 %s 不存在", rows+1, code))
				continue
			}
			input.SheepID = id
		}
		if name := get(record, "flock_name"); name != "" {
			id, ok := flockMap[name]
			if !ok {
				result.Errors = append(result.Errors, fmt.Sprintf("第 %d 行：羊群 %s 不存在", rows+1, name))
				continue
			}
			input.FlockID = id
		}
		if code := get(record, "batch_code"); code != "" {
			id, ok := batchMap[strings.ToUpper(code)]
			if !ok {
				result.Errors = append(result.Errors, fmt.Sprintf("第 %d 行：批次 %s 不存在", rows+1, code))
				continue
			}
			input.BatchID = id
		}
		if _, err := s.CreateTransaction(ctx, actorID, input); err != nil {
			if validation, ok := err.(*ValidationError); ok {
				var parts []string
				for key, value := range validation.Fields {
					parts = append(parts, key+": "+value)
				}
				result.Errors = append(result.Errors, fmt.Sprintf("第 %d 行：%s", rows+1, strings.Join(parts, "；")))
			} else {
				result.Errors = append(result.Errors, fmt.Sprintf("第 %d 行：%v", rows+1, err))
			}
			continue
		}
		result.Imported++
	}
	return result, nil
}

// ExportTransactionsCSV renders filtered transactions as CSV.
func (s *Service) ExportTransactionsCSV(ctx context.Context, params TransactionListParams) ([]byte, error) {
	params.Limit = 0
	params.Offset = 0
	items, _, err := s.ListTransactions(ctx, params)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	if err := writer.Write(transactionCSVHeader); err != nil {
		return nil, err
	}
	for _, item := range items {
		categoryCode := ""
		if item.CostCategory != nil {
			categoryCode = item.CostCategory.Code
		}
		if item.RevenueCategory != nil {
			categoryCode = item.RevenueCategory.Code
		}
		sheepCode := ""
		if item.Sheep != nil {
			sheepCode = item.Sheep.SheepCode
		}
		flockName := ""
		if item.Flock != nil {
			flockName = item.Flock.Name
		}
		batchCode := ""
		if item.Batch != nil {
			batchCode = item.Batch.Code
		}
		row := []string{
			item.Type, item.TransactionDate, categoryCode, item.Amount, item.Quantity, item.QuantityUnit,
			item.UnitPrice, item.Description, item.Supplier, item.Buyer, item.DocumentRef,
			item.AccountingStatus, item.PaymentStatus, item.PaymentDate,
			sheepCode, flockName, batchCode, item.SourceType, item.SourceID, item.Notes, item.Status,
		}
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *Service) sheepCodeMap(ctx context.Context) (map[string]string, error) {
	rows, err := s.client.Sheep.Query().Select(sheep.FieldID, sheep.FieldSheepCode).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("load sheep codes: %w", err)
	}
	out := make(map[string]string, len(rows))
	for _, row := range rows {
		out[row.SheepCode] = row.ID.String()
	}
	return out, nil
}

func (s *Service) flockNameMap(ctx context.Context) (map[string]string, error) {
	rows, err := s.client.Flock.Query().Select(flock.FieldID, flock.FieldName).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("load flocks: %w", err)
	}
	out := make(map[string]string, len(rows))
	for _, row := range rows {
		out[row.Name] = row.ID.String()
	}
	return out, nil
}

func (s *Service) batchCodeMap(ctx context.Context) (map[string]string, error) {
	rows, err := s.client.ProductionBatch.Query().Select(productionbatch.FieldID, productionbatch.FieldCode).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("load batches: %w", err)
	}
	out := make(map[string]string, len(rows))
	for _, row := range rows {
		out[strings.ToUpper(row.Code)] = row.ID.String()
	}
	return out, nil
}
