package repository

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"zerebro/internal/adapter/storage/postgres"
	"zerebro/internal/core/domain"
	"zerebro/internal/enums"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type CatalogRepository struct {
	db *postgres.DB
}

func NewCatalogRepository(db *postgres.DB) *CatalogRepository {
	return &CatalogRepository{db: db}
}

// ======================== Categories ========================

func (r *CatalogRepository) CreateCategory(ctx context.Context, c *domain.ProductCategory) (*domain.ProductCategory, error) {
	query, args, err := r.db.QueryBuilder.
		Insert("product_categories").
		Columns("org_id", "name", "description", "position", "is_active").
		Values(c.OrgID, c.Name, c.Description, c.Position, c.IsActive).
		Suffix("RETURNING id, org_id, name, description, position, is_active, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, err
	}
	return scanCategory(r.db.QueryRow(ctx, query, args...))
}

func (r *CatalogRepository) ListCategories(ctx context.Context, orgID int64, activeOnly bool) (domain.ProductCategories, error) {
	qb := r.db.QueryBuilder.
		Select("id", "org_id", "name", "description", "position", "is_active", "created_at", "updated_at").
		From("product_categories").
		Where(sq.Eq{"org_id": orgID}).
		Where("deleted_at IS NULL").
		OrderBy("position ASC", "id ASC")

	if activeOnly {
		qb = qb.Where(sq.Eq{"is_active": true})
	}

	query, args, err := qb.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(domain.ProductCategories, 0)
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (r *CatalogRepository) UpdateCategory(ctx context.Context, c *domain.ProductCategory) (*domain.ProductCategory, error) {
	query, args, err := r.db.QueryBuilder.
		Update("product_categories").
		Set("name", c.Name).
		Set("description", c.Description).
		Set("position", c.Position).
		Set("is_active", c.IsActive).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": c.ID, "org_id": c.OrgID}).
		Where("deleted_at IS NULL").
		Suffix("RETURNING id, org_id, name, description, position, is_active, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, err
	}
	out, err := scanCategory(r.db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCategoryNotFound
	}
	return out, err
}

func (r *CatalogRepository) DeleteCategory(ctx context.Context, orgID, categoryID int64) error {
	query, args, err := r.db.QueryBuilder.
		Update("product_categories").
		Set("deleted_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": categoryID, "org_id": orgID}).
		Where("deleted_at IS NULL").
		ToSql()
	if err != nil {
		return err
	}
	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrCategoryNotFound
	}
	return nil
}

// ======================== Products ========================

func (r *CatalogRepository) CreateProductTrx(ctx context.Context, tx pgx.Tx, p *domain.Product) (*domain.Product, error) {
	digitalB, err := json.Marshal(p.DigitalAsset)
	if err != nil {
		return nil, err
	}
	promoB, err := json.Marshal(p.Promotion)
	if err != nil {
		return nil, err
	}

	query, args, err := r.db.QueryBuilder.
		Insert("products").
		Columns(
			"org_id", "category_id", "slug", "name", "description", "image_key",
			"product_type", "digital_asset", "is_active", "is_featured", "is_splittable",
			"tags", "promotion", "position",
		).
		Values(
			p.OrgID, p.CategoryID, p.Slug, p.Name, p.Description, p.ImageKey,
			p.ProductType, digitalB, p.IsActive, p.IsFeatured, p.IsSplittable,
			p.Tags, promoB, p.Position,
		).
		Suffix("RETURNING id, org_id, category_id, slug, name, description, image_key, product_type, digital_asset, is_active, is_featured, is_splittable, tags, promotion, position, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, err
	}

	out, err := scanProductWrite(tx.QueryRow(ctx, query, args...))
	if err != nil {
		if r.db.ErrorCode(err) == enums.PgErrUniqueViolation {
			return nil, domain.ErrProductSlugTaken
		}
		return nil, err
	}
	return out, nil
}

func (r *CatalogRepository) UpdateProductTrx(ctx context.Context, tx pgx.Tx, p *domain.Product) (*domain.Product, error) {
	digitalB, err := json.Marshal(p.DigitalAsset)
	if err != nil {
		return nil, err
	}
	promoB, err := json.Marshal(p.Promotion)
	if err != nil {
		return nil, err
	}

	query, args, err := r.db.QueryBuilder.
		Update("products").
		Set("category_id", p.CategoryID).
		Set("slug", p.Slug).
		Set("name", p.Name).
		Set("description", p.Description).
		Set("image_key", p.ImageKey).
		Set("product_type", p.ProductType).
		Set("digital_asset", digitalB).
		Set("is_active", p.IsActive).
		Set("is_featured", p.IsFeatured).
		Set("is_splittable", p.IsSplittable).
		Set("tags", p.Tags).
		Set("promotion", promoB).
		Set("position", p.Position).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": p.ID, "org_id": p.OrgID}).
		Where("deleted_at IS NULL").
		Suffix("RETURNING id, org_id, category_id, slug, name, description, image_key, product_type, digital_asset, is_active, is_featured, is_splittable, tags, promotion, position, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, err
	}

	out, err := scanProductWrite(tx.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrProductNotFound
	}
	if r.db.ErrorCode(err) == enums.PgErrUniqueViolation {
		return nil, domain.ErrProductSlugTaken
	}
	return out, err
}

func (r *CatalogRepository) ReplaceVariantsTrx(ctx context.Context, tx pgx.Tx, orgID, productID int64, variants domain.ProductVariants) (domain.ProductVariants, error) {
	if _, err := tx.Exec(ctx, "UPDATE product_variants SET deleted_at = NOW() WHERE product_id = $1 AND org_id = $2 AND deleted_at IS NULL", productID, orgID); err != nil {
		return nil, err
	}

	out := make(domain.ProductVariants, 0, len(variants))
	for i, v := range variants {
		attrB, err := json.Marshal(v.Attributes)
		if err != nil {
			return nil, err
		}
		var inserted domain.ProductVariant
		var attrOut []byte
		err = tx.QueryRow(ctx, `
			INSERT INTO product_variants (product_id, org_id, sku, label, attributes, price, original_price, image_key, is_active, position)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id, product_id, org_id, sku, label, attributes, price, original_price, image_key, is_active, position
		`, productID, orgID, v.SKU, v.Label, attrB, v.Price, v.OriginalPrice, v.ImageKey, v.IsActive, i).Scan(
			&inserted.ID, &inserted.ProductID, &inserted.OrgID, &inserted.SKU, &inserted.Label,
			&attrOut, &inserted.Price, &inserted.OriginalPrice, &inserted.ImageKey, &inserted.IsActive, &inserted.Position,
		)
		if err != nil {
			if r.db.ErrorCode(err) == enums.PgErrUniqueViolation {
				return nil, domain.ErrDuplicateSKU
			}
			return nil, err
		}
		_ = json.Unmarshal(attrOut, &inserted.Attributes)

		_, err = tx.Exec(ctx, `
			INSERT INTO variant_stock (variant_id, org_id, quantity, reserved, low_stock_threshold, track_inventory)
			VALUES ($1, $2, $3, 0, $4, $5)
		`, inserted.ID, orgID, v.Stock.Quantity, v.Stock.LowStockThreshold, v.Stock.TrackInventory)
		if err != nil {
			return nil, err
		}
		inserted.Stock = domain.VariantStock{
			VariantID:         inserted.ID,
			OrgID:             orgID,
			Quantity:          v.Stock.Quantity,
			Reserved:          0,
			LowStockThreshold: v.Stock.LowStockThreshold,
			TrackInventory:    v.Stock.TrackInventory,
		}
		out = append(out, inserted)
	}
	return out, nil
}

func (r *CatalogRepository) ReplaceModifierGroupsTrx(ctx context.Context, tx pgx.Tx, orgID, productID int64, groups domain.ModifierGroups) (domain.ModifierGroups, error) {
	if _, err := tx.Exec(ctx, "DELETE FROM product_modifier_groups WHERE product_id = $1 AND org_id = $2", productID, orgID); err != nil {
		return nil, err
	}

	out := make(domain.ModifierGroups, 0, len(groups))
	for i, g := range groups {
		var insertedGroup domain.ModifierGroup
		err := tx.QueryRow(ctx, `
			INSERT INTO product_modifier_groups (product_id, org_id, name, min_select, max_select, is_required, position)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, product_id, org_id, name, min_select, max_select, is_required, position
		`, productID, orgID, g.Name, g.MinSelect, g.MaxSelect, g.IsRequired, i).Scan(
			&insertedGroup.ID, &insertedGroup.ProductID, &insertedGroup.OrgID, &insertedGroup.Name,
			&insertedGroup.MinSelect, &insertedGroup.MaxSelect, &insertedGroup.IsRequired, &insertedGroup.Position,
		)
		if err != nil {
			return nil, err
		}

		insertedGroup.Modifiers = make([]domain.Modifier, 0, len(g.Modifiers))
		for j, m := range g.Modifiers {
			var insertedMod domain.Modifier
			err = tx.QueryRow(ctx, `
				INSERT INTO product_modifiers (group_id, org_id, name, price_delta, is_active, position)
				VALUES ($1, $2, $3, $4, $5, $6)
				RETURNING id, group_id, org_id, name, price_delta, is_active, position
			`, insertedGroup.ID, orgID, m.Name, m.PriceDelta, m.IsActive, j).Scan(
				&insertedMod.ID, &insertedMod.GroupID, &insertedMod.OrgID, &insertedMod.Name,
				&insertedMod.PriceDelta, &insertedMod.IsActive, &insertedMod.Position,
			)
			if err != nil {
				return nil, err
			}
			insertedGroup.Modifiers = append(insertedGroup.Modifiers, insertedMod)
		}
		out = append(out, insertedGroup)
	}
	return out, nil
}

func (r *CatalogRepository) ListProducts(ctx context.Context, orgID int64, filters domain.ProductFilters) (domain.Products, error) {
	qb := r.db.QueryBuilder.
		Select(
			"p.id", "p.org_id", "p.category_id", "p.slug", "p.name", "p.description", "p.image_key",
			"p.product_type", "p.digital_asset", "p.is_active", "p.is_featured", "p.is_splittable",
			"p.tags", "p.promotion", "p.position", "p.created_at", "p.updated_at",
			"COALESCE(c.name, '')",
		).
		From("products p").
		LeftJoin("product_categories c ON c.id = p.category_id AND c.deleted_at IS NULL").
		Where(sq.Eq{"p.org_id": orgID}).
		Where("p.deleted_at IS NULL").
		OrderBy("p.position ASC", "p.id ASC")

	if filters.CategoryID != nil {
		qb = qb.Where(sq.Eq{"p.category_id": *filters.CategoryID})
	}
	if filters.ActiveOnly {
		qb = qb.Where(sq.Eq{"p.is_active": true})
	}
	if filters.FeaturedOnly {
		qb = qb.Where(sq.Eq{"p.is_featured": true})
	}
	if q := strings.TrimSpace(filters.Search); q != "" {
		pattern := "%" + q + "%"
		qb = qb.Where(sq.Or{
			sq.ILike{"p.name": pattern},
			sq.ILike{"COALESCE(p.description, '')": pattern},
		})
	}

	query, args, err := qb.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make(domain.Products, 0)
	productIDs := make([]int64, 0)
	for rows.Next() {
		p, err := scanProductRead(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, *p)
		productIDs = append(productIDs, p.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(productIDs) == 0 {
		return products, nil
	}

	return r.hydrateProducts(ctx, products, productIDs)
}

func (r *CatalogRepository) GetProductByID(ctx context.Context, orgID, productID int64) (*domain.Product, error) {
	return r.getProductSingle(ctx, sq.Eq{"p.org_id": orgID, "p.id": productID})
}

func (r *CatalogRepository) GetProductBySlug(ctx context.Context, orgID int64, slug string) (*domain.Product, error) {
	return r.getProductSingle(ctx, sq.Eq{"p.org_id": orgID, "p.slug": slug, "p.is_active": true})
}

func (r *CatalogRepository) getProductSingle(ctx context.Context, where sq.Eq) (*domain.Product, error) {
	query, args, err := r.db.QueryBuilder.
		Select(
			"p.id", "p.org_id", "p.category_id", "p.slug", "p.name", "p.description", "p.image_key",
			"p.product_type", "p.digital_asset", "p.is_active", "p.is_featured", "p.is_splittable",
			"p.tags", "p.promotion", "p.position", "p.created_at", "p.updated_at",
			"COALESCE(c.name, '')",
		).
		From("products p").
		LeftJoin("product_categories c ON c.id = p.category_id AND c.deleted_at IS NULL").
		Where(where).
		Where("p.deleted_at IS NULL").
		ToSql()
	if err != nil {
		return nil, err
	}

	p, err := scanProductRead(r.db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}

	hydrated, err := r.hydrateProducts(ctx, domain.Products{*p}, []int64{p.ID})
	if err != nil {
		return nil, err
	}
	return &hydrated[0], nil
}

func (r *CatalogRepository) DeleteProduct(ctx context.Context, orgID, productID int64) error {
	tag, err := r.db.Exec(ctx, "UPDATE products SET deleted_at = NOW() WHERE id = $1 AND org_id = $2 AND deleted_at IS NULL", productID, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}

// ======================== Google Sheets Links ========================

func (r *CatalogRepository) UpsertSheetLink(ctx context.Context, link *domain.CatalogSheetLink) (*domain.CatalogSheetLink, error) {
	query, args, err := r.db.QueryBuilder.
		Insert("catalog_sheet_links").
		Columns("org_id", "entity", "sheet_url", "sheet_id", "gid", "last_synced_at", "last_row_count", "last_error").
		Values(link.OrgID, link.Entity, link.SheetURL, link.SheetID, link.GID, link.LastSyncedAt, link.LastRowCount, link.LastError).
		Suffix(`ON CONFLICT (org_id, entity) DO UPDATE SET
			sheet_url = EXCLUDED.sheet_url,
			sheet_id = EXCLUDED.sheet_id,
			gid = EXCLUDED.gid,
			last_synced_at = COALESCE(EXCLUDED.last_synced_at, catalog_sheet_links.last_synced_at),
			last_row_count = COALESCE(EXCLUDED.last_row_count, catalog_sheet_links.last_row_count),
			last_error = EXCLUDED.last_error,
			updated_at = NOW()
		RETURNING id, org_id, entity, sheet_url, sheet_id, gid, last_synced_at, last_row_count, last_error, created_at, updated_at`).
		ToSql()
	if err != nil {
		return nil, err
	}
	return scanSheetLink(r.db.QueryRow(ctx, query, args...))
}

func (r *CatalogRepository) ListSheetLinks(ctx context.Context, orgID int64) ([]domain.CatalogSheetLink, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, org_id, entity, sheet_url, sheet_id, gid, last_synced_at, last_row_count, last_error, created_at, updated_at
		FROM catalog_sheet_links WHERE org_id = $1 ORDER BY entity ASC
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.CatalogSheetLink, 0)
	for rows.Next() {
		link, err := scanSheetLink(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *link)
	}
	return out, rows.Err()
}

func (r *CatalogRepository) DeleteSheetLink(ctx context.Context, orgID int64, entity string) error {
	tag, err := r.db.Exec(ctx, "DELETE FROM catalog_sheet_links WHERE org_id = $1 AND entity = $2", orgID, entity)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrSheetLinkNotFound
	}
	return nil
}

func scanSheetLink(row pgx.Row) (*domain.CatalogSheetLink, error) {
	var l domain.CatalogSheetLink
	if err := row.Scan(
		&l.ID, &l.OrgID, &l.Entity, &l.SheetURL, &l.SheetID, &l.GID,
		&l.LastSyncedAt, &l.LastRowCount, &l.LastError, &l.CreatedAt, &l.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *CatalogRepository) hydrateProducts(ctx context.Context, products domain.Products, productIDs []int64) (domain.Products, error) {
	// 1. Variants + Stock
	vRows, err := r.db.Query(ctx, `
		SELECT v.id, v.product_id, v.org_id, v.sku, v.label, v.attributes, v.price, v.original_price, v.image_key, v.is_active, v.position,
		       COALESCE(s.quantity, 0), COALESCE(s.reserved, 0), COALESCE(s.low_stock_threshold, 5), COALESCE(s.track_inventory, false)
		FROM product_variants v
		LEFT JOIN variant_stock s ON s.variant_id = v.id
		WHERE v.product_id = ANY($1) AND v.deleted_at IS NULL
		ORDER BY v.position ASC, v.id ASC
	`, productIDs)
	if err != nil {
		return nil, err
	}
	defer vRows.Close()

	variantsByProd := make(map[int64]domain.ProductVariants)
	for vRows.Next() {
		var v domain.ProductVariant
		var attrB []byte
		if err := vRows.Scan(
			&v.ID, &v.ProductID, &v.OrgID, &v.SKU, &v.Label, &attrB, &v.Price, &v.OriginalPrice, &v.ImageKey, &v.IsActive, &v.Position,
			&v.Stock.Quantity, &v.Stock.Reserved, &v.Stock.LowStockThreshold, &v.Stock.TrackInventory,
		); err != nil {
			return nil, err
		}
		v.Stock.VariantID = v.ID
		v.Stock.OrgID = v.OrgID
		_ = json.Unmarshal(attrB, &v.Attributes)
		variantsByProd[v.ProductID] = append(variantsByProd[v.ProductID], v)
	}

	// 2. Modifier Groups + Modifiers
	gRows, err := r.db.Query(ctx, `
		SELECT id, product_id, org_id, name, min_select, max_select, is_required, position
		FROM product_modifier_groups
		WHERE product_id = ANY($1)
		ORDER BY position ASC, id ASC
	`, productIDs)
	if err != nil {
		return nil, err
	}
	defer gRows.Close()

	groupsByProd := make(map[int64]domain.ModifierGroups)
	groupIDs := make([]int64, 0)
	for gRows.Next() {
		var g domain.ModifierGroup
		if err := gRows.Scan(&g.ID, &g.ProductID, &g.OrgID, &g.Name, &g.MinSelect, &g.MaxSelect, &g.IsRequired, &g.Position); err != nil {
			return nil, err
		}
		g.Modifiers = []domain.Modifier{}
		groupsByProd[g.ProductID] = append(groupsByProd[g.ProductID], g)
		groupIDs = append(groupIDs, g.ID)
	}

	modsByGroup := make(map[int64][]domain.Modifier)
	if len(groupIDs) > 0 {
		mRows, err := r.db.Query(ctx, `
			SELECT id, group_id, org_id, name, price_delta, is_active, position
			FROM product_modifiers
			WHERE group_id = ANY($1)
			ORDER BY position ASC, id ASC
		`, groupIDs)
		if err != nil {
			return nil, err
		}
		defer mRows.Close()

		for mRows.Next() {
			var m domain.Modifier
			if err := mRows.Scan(&m.ID, &m.GroupID, &m.OrgID, &m.Name, &m.PriceDelta, &m.IsActive, &m.Position); err != nil {
				return nil, err
			}
			modsByGroup[m.GroupID] = append(modsByGroup[m.GroupID], m)
		}
	}

	for i := range products {
		pid := products[i].ID
		products[i].Variants = variantsByProd[pid]
		if products[i].Variants == nil {
			products[i].Variants = domain.ProductVariants{}
		}
		gs := groupsByProd[pid]
		for j := range gs {
			if mods, ok := modsByGroup[gs[j].ID]; ok {
				gs[j].Modifiers = mods
			}
		}
		if gs == nil {
			gs = domain.ModifierGroups{}
		}
		products[i].ModifierGroups = gs
	}

	return products, nil
}

func scanCategory(row pgx.Row) (*domain.ProductCategory, error) {
	var c domain.ProductCategory
	if err := row.Scan(&c.ID, &c.OrgID, &c.Name, &c.Description, &c.Position, &c.IsActive, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, err
	}
	return &c, nil
}

func scanProductWrite(row pgx.Row) (*domain.Product, error) {
	var p domain.Product
	var digitalB, promoB []byte
	if err := row.Scan(
		&p.ID, &p.OrgID, &p.CategoryID, &p.Slug, &p.Name, &p.Description, &p.ImageKey,
		&p.ProductType, &digitalB, &p.IsActive, &p.IsFeatured, &p.IsSplittable,
		&p.Tags, &promoB, &p.Position, &p.CreatedAt, &p.UpdatedAt,
	); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(digitalB, &p.DigitalAsset)
	_ = json.Unmarshal(promoB, &p.Promotion)
	return &p, nil
}

func scanProductRead(row pgx.Row) (*domain.Product, error) {
	var p domain.Product
	var digitalB, promoB []byte
	if err := row.Scan(
		&p.ID, &p.OrgID, &p.CategoryID, &p.Slug, &p.Name, &p.Description, &p.ImageKey,
		&p.ProductType, &digitalB, &p.IsActive, &p.IsFeatured, &p.IsSplittable,
		&p.Tags, &promoB, &p.Position, &p.CreatedAt, &p.UpdatedAt,
		&p.CategoryName,
	); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(digitalB, &p.DigitalAsset)
	_ = json.Unmarshal(promoB, &p.Promotion)
	return &p, nil
}
