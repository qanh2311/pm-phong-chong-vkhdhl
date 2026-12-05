package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"
	"github.com/jackc/pgx/v5/pgconn"
)

type RoleHandler struct { repo *repositories.RoleRepository }
func NewRoleHandler(repo *repositories.RoleRepository) *RoleHandler { return &RoleHandler{repo:repo} }

func (h *RoleHandler) List(w http.ResponseWriter,r *http.Request) {
	page,_:=strconv.Atoi(r.URL.Query().Get("page")); if page<1{page=1}
	limit,_:=strconv.Atoi(r.URL.Query().Get("limit")); if limit<1{limit=20}; if limit>100{limit=100}
	items,total,err:=h.repo.List(r.Context(),r.URL.Query().Get("search"),limit,(page-1)*limit)
	if err!=nil{http.Error(w,"Không thể tải danh sách vai trò",http.StatusInternalServerError);return}
	writeJSON(w,http.StatusOK,map[string]any{"data":items,"pagination":map[string]any{"page":page,"limit":limit,"total":total}})
}
func (h *RoleHandler) Get(w http.ResponseWriter,r *http.Request) {
	id,ok:=roleID(w,r);if !ok{return}; item,err:=h.repo.Get(r.Context(),id)
	if errors.Is(err,repositories.ErrRoleNotFound){http.Error(w,"Không tìm thấy vai trò",http.StatusNotFound);return}
	if err!=nil{http.Error(w,"Không thể tải vai trò",http.StatusInternalServerError);return};writeJSON(w,http.StatusOK,item)
}
func (h *RoleHandler) Permissions(w http.ResponseWriter,r *http.Request) {
	items,err:=h.repo.ListPermissions(r.Context());if err!=nil{http.Error(w,"Không thể tải danh sách quyền",http.StatusInternalServerError);return};writeJSON(w,http.StatusOK,map[string]any{"data":items})
}
func (h *RoleHandler) Create(w http.ResponseWriter,r *http.Request) {
	var input models.RoleRequest;if !decodeJSONBody(w,r,&input,1<<20){return}
	if err:=validateRole(&input,true);err!=nil{http.Error(w,err.Error(),http.StatusBadRequest);return}
	item,err:=h.repo.Create(r.Context(),input);if errors.Is(err,repositories.ErrInvalidPermissions){http.Error(w,"Danh sách quyền không hợp lệ hoặc chứa quyền không tồn tại",http.StatusBadRequest);return};if err!=nil{var pgErr *pgconn.PgError;if errors.As(err,&pgErr)&&pgErr.Code=="23505"{http.Error(w,"Mã vai trò đã tồn tại",http.StatusConflict);return};http.Error(w,"Không thể tạo vai trò",http.StatusInternalServerError);return}
	writeJSON(w,http.StatusCreated,item)
}
func (h *RoleHandler) Update(w http.ResponseWriter,r *http.Request) {
	id,ok:=roleID(w,r);if !ok{return};var input models.RoleRequest;if !decodeJSONBody(w,r,&input,1<<20){return}
	if err:=validateRole(&input,false);err!=nil{http.Error(w,err.Error(),http.StatusBadRequest);return}
	item,err:=h.repo.Update(r.Context(),id,input)
	if errors.Is(err,repositories.ErrInvalidPermissions){http.Error(w,"Danh sách quyền không hợp lệ hoặc chứa quyền không tồn tại",http.StatusBadRequest);return}
	if errors.Is(err,repositories.ErrRoleNotFound){http.Error(w,"Không tìm thấy vai trò",http.StatusNotFound);return}
	if errors.Is(err,repositories.ErrSystemRole){http.Error(w,"Không được thay đổi mã, tên, trạng thái hoặc quyền của vai trò hệ thống",http.StatusConflict);return}
	if err!=nil{var pgErr *pgconn.PgError;if errors.As(err,&pgErr)&&pgErr.Code=="23505"{http.Error(w,"Mã vai trò đã tồn tại",http.StatusConflict);return};http.Error(w,"Không thể cập nhật vai trò",http.StatusInternalServerError);return}
	writeJSON(w,http.StatusOK,item)
}
func (h *RoleHandler) Delete(w http.ResponseWriter,r *http.Request) {
	id,ok:=roleID(w,r);if !ok{return};err:=h.repo.Delete(r.Context(),id)
	switch {case errors.Is(err,repositories.ErrRoleNotFound):http.Error(w,"Không tìm thấy vai trò",http.StatusNotFound)
	case errors.Is(err,repositories.ErrSystemRole):http.Error(w,"Không thể xóa vai trò hệ thống",http.StatusConflict)
	case errors.Is(err,repositories.ErrRoleInUse):http.Error(w,"Không thể xóa vai trò đang được gán cho người dùng",http.StatusConflict)
	case err!=nil:http.Error(w,"Không thể xóa vai trò",http.StatusInternalServerError)
	default:w.WriteHeader(http.StatusNoContent)}
}
func roleID(w http.ResponseWriter,r *http.Request)(int64,bool){id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil||id<=0{http.Error(w,"ID không hợp lệ",http.StatusBadRequest);return 0,false};return id,true}
func validateRole(input *models.RoleRequest,creating bool) error {
	input.Code=strings.TrimSpace(input.Code);input.Name=strings.TrimSpace(input.Name)
	if creating||input.Code!="" {if utf8.RuneCountInString(input.Code)<2||utf8.RuneCountInString(input.Code)>50{return errors.New("Mã vai trò phải có từ 2 đến 50 ký tự")}}
	if creating||input.Name!="" {if utf8.RuneCountInString(input.Name)<2||utf8.RuneCountInString(input.Name)>255{return errors.New("Tên vai trò phải có từ 2 đến 255 ký tự")}}
	if input.Description!=nil {v:=strings.TrimSpace(*input.Description);input.Description=&v}
	return nil
}
func writeJSON(w http.ResponseWriter,status int,value any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(status);_ = json.NewEncoder(w).Encode(value)}
