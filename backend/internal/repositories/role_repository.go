package repositories

import (
	"context"
	"errors"
	"strings"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRoleNotFound = errors.New("role not found")
	ErrSystemRole   = errors.New("system role cannot be modified or deleted")
	ErrRoleInUse    = errors.New("role is assigned to users")
	ErrDuplicateRoleCode = errors.New("role code already exists")
	ErrInvalidPermissions = errors.New("one or more permissions are invalid")
)

type RoleRepository struct { pool *pgxpool.Pool }

func NewRoleRepository(pool *pgxpool.Pool) *RoleRepository { return &RoleRepository{pool: pool} }

func (repo *RoleRepository) List(ctx context.Context, search string, limit, offset int) ([]models.Role, int64, error) {
	rows, err := repo.pool.Query(ctx, `
		SELECT id, code, name, description, is_system, is_active
		FROM roles
		WHERE deleted_at IS NULL
		  AND ($1 = '' OR code ILIKE '%' || $1 || '%' OR name ILIKE '%' || $1 || '%')
		ORDER BY is_system DESC, name, id
		LIMIT $2 OFFSET $3`, strings.TrimSpace(search), limit, offset)
	if err != nil { return nil, 0, err }
	defer rows.Close()
	items := make([]models.Role, 0)
	for rows.Next() {
		var item models.Role
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.Description, &item.IsSystem, &item.IsActive); err != nil { return nil, 0, err }
		item.Permissions = []models.Permission{}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil { return nil, 0, err }
	var total int64
	err = repo.pool.QueryRow(ctx, `SELECT COUNT(*) FROM roles WHERE deleted_at IS NULL AND ($1 = '' OR code ILIKE '%' || $1 || '%' OR name ILIKE '%' || $1 || '%')`, strings.TrimSpace(search)).Scan(&total)
	return items, total, err
}

func (repo *RoleRepository) Get(ctx context.Context, id int64) (models.Role, error) {
	var item models.Role
	err := repo.pool.QueryRow(ctx, `SELECT id, code, name, description, is_system, is_active FROM roles WHERE id=$1 AND deleted_at IS NULL`, id).
		Scan(&item.ID, &item.Code, &item.Name, &item.Description, &item.IsSystem, &item.IsActive)
	if errors.Is(err, pgx.ErrNoRows) { return item, ErrRoleNotFound }
	if err != nil { return item, err }
	item.Permissions = make([]models.Permission, 0)
	rows, err := repo.pool.Query(ctx, `SELECT p.id,p.code,p.name,p.module,p.description FROM permissions p JOIN role_permissions rp ON rp.permission_id=p.id WHERE rp.role_id=$1 ORDER BY p.module,p.code`, id)
	if err != nil { return item, err }
	defer rows.Close()
	for rows.Next() {
		var p models.Permission
		if err := rows.Scan(&p.ID,&p.Code,&p.Name,&p.Module,&p.Description); err != nil { return item, err }
		item.Permissions = append(item.Permissions,p)
	}
	return item, rows.Err()
}

func (repo *RoleRepository) ListPermissions(ctx context.Context) ([]models.Permission, error) {
	rows, err := repo.pool.Query(ctx, `SELECT id,code,name,module,description FROM permissions ORDER BY module,code`)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]models.Permission,0)
	for rows.Next() { var p models.Permission; if err:=rows.Scan(&p.ID,&p.Code,&p.Name,&p.Module,&p.Description); err!=nil{return nil,err}; items=append(items,p) }
	return items, rows.Err()
}

func (repo *RoleRepository) Create(ctx context.Context, input models.RoleRequest) (models.Role,error) {
	tx,err:=repo.pool.Begin(ctx); if err!=nil{return models.Role{},err}; defer tx.Rollback(ctx)
	var id int64
	err=tx.QueryRow(ctx,`INSERT INTO roles(code,name,description,is_active) VALUES($1,$2,$3,COALESCE($4,TRUE)) RETURNING id`,input.Code,input.Name,input.Description,input.IsActive).Scan(&id)
	if err!=nil{return models.Role{},err}
	if err=replaceRolePermissions(ctx,tx,id,input.PermissionIDs); err!=nil{return models.Role{},err}
	if err=tx.Commit(ctx); err!=nil{return models.Role{},err}
	return repo.Get(ctx,id)
}

func (repo *RoleRepository) Update(ctx context.Context,id int64,input models.RoleRequest) (models.Role,error) {
	tx,err:=repo.pool.Begin(ctx); if err!=nil{return models.Role{},err}; defer tx.Rollback(ctx)
	var system, currentActive bool
	err=tx.QueryRow(ctx,`SELECT is_system, is_active FROM roles WHERE id=$1 AND deleted_at IS NULL FOR UPDATE`,id).Scan(&system, &currentActive)
	if errors.Is(err,pgx.ErrNoRows){return models.Role{},ErrRoleNotFound}; if err!=nil{return models.Role{},err}
	if system {
		var currentCode, currentName string
		if err=tx.QueryRow(ctx,`SELECT code, name FROM roles WHERE id=$1`,id).Scan(&currentCode,&currentName);err!=nil{return models.Role{},err}
		if (input.Code!="" && input.Code!=currentCode) || (input.Name!="" && input.Name!=currentName) ||
			(input.IsActive!=nil && *input.IsActive!=currentActive) {
			return models.Role{},ErrSystemRole
		}
		if input.PermissionIDs!=nil {
			var same bool
			err=tx.QueryRow(ctx,`
				SELECT
					(SELECT COUNT(*) FROM role_permissions WHERE role_id=$1) =
					 cardinality($2::bigint[])
					AND NOT EXISTS (
						(SELECT permission_id FROM role_permissions WHERE role_id=$1
						 EXCEPT SELECT unnest($2::bigint[]))
						UNION ALL
						(SELECT unnest($2::bigint[])
						 EXCEPT SELECT permission_id FROM role_permissions WHERE role_id=$1)
					)
			`,id,input.PermissionIDs).Scan(&same)
			if err!=nil{return models.Role{},err}
			if !same{return models.Role{},ErrSystemRole}
		}
	}
	_,err=tx.Exec(ctx,`UPDATE roles SET code=CASE WHEN $2='' THEN code ELSE $2 END, name=CASE WHEN $3='' THEN name ELSE $3 END, description=$4, is_active=COALESCE($5,is_active), updated_at=NOW() WHERE id=$1`,id,input.Code,input.Name,input.Description,input.IsActive)
	if err!=nil{return models.Role{},err}
	if input.PermissionIDs!=nil { if err=replaceRolePermissions(ctx,tx,id,input.PermissionIDs);err!=nil{return models.Role{},err} }
	if err=tx.Commit(ctx);err!=nil{return models.Role{},err}
	return repo.Get(ctx,id)
}

func replaceRolePermissions(ctx context.Context, tx pgx.Tx, roleID int64, ids []int64) error {
	seen := make(map[int64]struct{}, len(ids))
	for _, permissionID := range ids {
		if permissionID <= 0 {
			return ErrInvalidPermissions
		}
		if _, exists := seen[permissionID]; exists {
			return ErrInvalidPermissions
		}
		seen[permissionID] = struct{}{}
	}
	if len(ids) > 0 {
		var existing int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM permissions WHERE id = ANY($1::bigint[])`, ids).Scan(&existing); err != nil {
			return err
		}
		if existing != len(ids) {
			return ErrInvalidPermissions
		}
	}
	_, err := tx.Exec(ctx, `DELETE FROM role_permissions WHERE role_id=$1`, roleID)
	if err != nil {
		return err
	}
	for _, permissionID := range ids {
		if _, err = tx.Exec(ctx, `INSERT INTO role_permissions(role_id,permission_id) VALUES($1,$2)`, roleID, permissionID); err != nil {
			return err
		}
	}
	return nil
}

func (repo *RoleRepository) Delete(ctx context.Context,id int64) error {
	tx,err:=repo.pool.Begin(ctx); if err!=nil{return err}; defer tx.Rollback(ctx)
	var system bool
	err=tx.QueryRow(ctx,`SELECT is_system FROM roles WHERE id=$1 AND deleted_at IS NULL FOR UPDATE`,id).Scan(&system)
	if errors.Is(err,pgx.ErrNoRows){return ErrRoleNotFound}; if err!=nil{return err}
	if system{return ErrSystemRole}
	var assigned bool
	if err=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM user_roles WHERE role_id=$1)`,id).Scan(&assigned);err!=nil{return err}
	if assigned{return ErrRoleInUse}
	_,err=tx.Exec(ctx,`UPDATE roles SET deleted_at=NOW(),is_active=FALSE,updated_at=NOW() WHERE id=$1`,id); if err!=nil{return err}
	return tx.Commit(ctx)
}
