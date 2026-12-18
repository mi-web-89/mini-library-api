package utils

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	DefaultPage  = 1
	DefaultLimit = 10
	MaxLimit     = 100
	DefaultSort  = "Id asc"
)

var (
	ErrInvalidPage         = errors.New("invalid page")
	ErrInvalidLimit        = errors.New("invalid limit")
	ErrInvalidSort         = errors.New("invalid sort")
	ErrInvalidSearchColumn = errors.New("invalid search column")

	sortColumnPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

type Pagination struct {
	Limit      int    `json:"limit,omitempty" query:"limit"`
	Page       int    `json:"page,omitempty" query:"page"`
	Sort       string `json:"sort,omitempty" query:"sort"`
	Search     string `json:"search,omitempty" query:"search"`
	TotalRows  int64  `json:"total_rows"`
	TotalPages int    `json:"total_pages"`
	Keyword    string `json:"keyword"`
	Rows       any    `json:"rows"`
}

type sortOption struct {
	column string
	desc   bool
}

// ParsePagination memvalidasi dan menormalisasi query pagination dari request.
func ParsePagination(pageRaw, limitRaw, sort, search, keyword string) (Pagination, error) {
	page := DefaultPage

	if strings.TrimSpace(pageRaw) != "" {
		value, err := strconv.Atoi(strings.TrimSpace(pageRaw))
		if err != nil || value < 0 {
			return Pagination{}, fmt.Errorf("%w: %q", ErrInvalidPage, pageRaw)
		}
		if value > 0 {
			page = value
		}
	}

	limit := DefaultLimit

	if strings.TrimSpace(limitRaw) != "" {
		value, err := strconv.Atoi(strings.TrimSpace(limitRaw))
		if err != nil || value < 0 {
			return Pagination{}, fmt.Errorf("%w: %q", ErrInvalidLimit, limitRaw)
		}
		if value > 0 {
			limit = value
		}
	}

	if limit > MaxLimit {
		limit = MaxLimit
	}

	if _, err := parseSort(sort); err != nil {
		return Pagination{}, err
	}

	return Pagination{
		Page:    page,
		Limit:   limit,
		Sort:    sort,
		Search:  search,
		Keyword: keyword,
	}, nil
}

func (p *Pagination) GetOffset() int {
	page := p.GetPage()
	limit := p.GetLimit()

	if page-1 > math.MaxInt/limit {
		return math.MaxInt
	}

	return (page - 1) * limit
}

func (p *Pagination) GetLimit() int {
	if p.Limit <= 0 {
		p.Limit = DefaultLimit
	}
	if p.Limit > MaxLimit {
		p.Limit = MaxLimit
	}
	return p.Limit
}

func (p *Pagination) GetPage() int {
	if p.Page <= 0 {
		p.Page = DefaultPage
	}
	return p.Page
}

func (p *Pagination) GetSort() string {
	option, err := parseSort(p.Sort)
	if err != nil {
		p.Sort = DefaultSort
		return p.Sort
	}

	direction := "asc"
	if option.desc {
		direction = "desc"
	}
	p.Sort = fmt.Sprintf("%s %s", option.column, direction)

	return p.Sort
}

func (p *Pagination) GetSearch() string {
	return p.Search
}

func parseSort(sort string) (sortOption, error) {
	sort = strings.TrimSpace(sort)
	if sort == "" {
		sort = DefaultSort
	}

	parts := strings.Fields(sort)
	if len(parts) == 0 || len(parts) > 2 {
		return sortOption{}, fmt.Errorf("%w: %q", ErrInvalidSort, sort)
	}

	column := parts[0]
	if !sortColumnPattern.MatchString(column) {
		return sortOption{}, fmt.Errorf("%w: %q", ErrInvalidSort, sort)
	}

	desc := false
	if len(parts) == 2 {
		switch strings.ToLower(parts[1]) {
		case "asc":
			desc = false
		case "desc":
			desc = true
		default:
			return sortOption{}, fmt.Errorf("%w: %q", ErrInvalidSort, sort)
		}
	}

	return sortOption{column: column, desc: desc}, nil
}

func calculateTotalPages(totalRows int64, limit int) int {
	if totalRows <= 0 || limit <= 0 {
		return 0
	}

	pages := totalRows / int64(limit)
	if totalRows%int64(limit) != 0 {
		pages++
	}

	return int(pages)
}

func Paginate(value any, pagination *Pagination, _ *gorm.DB) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return applyPagination(db, value, pagination)
	}
}

func PaginateByBookCategory(value any, pagination *Pagination, categoryID uint, _ *gorm.DB) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return applyPagination(db, value, pagination, func(tx *gorm.DB) *gorm.DB {
			return tx.Where("category_id = ?", categoryID)
		})
	}
}

func preparePagination(db *gorm.DB, value any, pagination *Pagination) (*gorm.Statement, sortOption, string, error) {
	if pagination == nil {
		return nil, sortOption{}, "", errors.New("pagination is nil")
	}

	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(value); err != nil {
		return nil, sortOption{}, "", err
	}

	parsedSort, err := parseSort(pagination.Sort)
	if err != nil {
		return nil, sortOption{}, "", err
	}

	sortField := stmt.Schema.LookUpField(parsedSort.column)
	if sortField == nil {
		return nil, sortOption{}, "", fmt.Errorf("%w: %q", ErrInvalidSort, parsedSort.column)
	}
	return stmt, parsedSort, sortField.DBName, nil
}

func paginationSearchCondition(stmt *gorm.Statement, pagination *Pagination) (clause.Expression, error) {
	var searchCondition clause.Expression
	keyword := strings.TrimSpace(pagination.Keyword)
	if keyword != "" || pagination.Search != "" {
		if keyword == "" {
			return nil, fmt.Errorf("%w: keyword is empty", ErrInvalidSearchColumn)
		}

		searchField := stmt.Schema.LookUpField(keyword)
		if searchField == nil {
			return nil, fmt.Errorf("%w: %q", ErrInvalidSearchColumn, keyword)
		}

		searchCondition = clause.Like{
			Column: clause.Column{Name: searchField.DBName},
			Value:  pagination.GetSearch() + "%",
		}
	}
	return searchCondition, nil
}

func applyPagination(db *gorm.DB, value any, pagination *Pagination, filters ...func(*gorm.DB) *gorm.DB) *gorm.DB {
	stmt, sortOption, sortColumn, err := preparePagination(db, value, pagination)
	if err != nil {
		db.AddError(err)
		return db
	}
	searchCondition, err := paginationSearchCondition(stmt, pagination)
	if err != nil {
		db.AddError(err)
		return db
	}

	applySearch := func(tx *gorm.DB) *gorm.DB {
		if searchCondition == nil {
			return tx
		}
		return tx.Where(searchCondition)
	}

	query := applySearch(db.Session(&gorm.Session{}))
	for _, filter := range filters {
		if filter != nil {
			query = filter(query)
		}
	}

	countQuery := db.Session(&gorm.Session{})
	for _, filter := range filters {
		if filter != nil {
			countQuery = filter(countQuery)
		}
	}
	countQuery = applySearch(countQuery).Model(value)
	countQuery.Statement.Preloads = nil

	var totalRows int64
	if err := countQuery.Count(&totalRows).Error; err != nil {
		query.AddError(err)
		return query
	}

	pagination.TotalRows = totalRows
	pagination.TotalPages = calculateTotalPages(totalRows, pagination.GetLimit())

	return query.
		Order(clause.OrderByColumn{
			Column: clause.Column{Name: sortColumn},
			Desc:   sortOption.desc,
		}).
		Offset(pagination.GetOffset()).
		Limit(pagination.GetLimit())
}
