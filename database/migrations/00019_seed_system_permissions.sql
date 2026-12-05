-- +goose Up

-- UC20-30: Seed permission catalog. Permission definitions are system-managed;
-- administrators assign these permissions to roles but cannot create permissions.
INSERT INTO permissions (code, name, module, description) VALUES
    ('system_role:read', 'Xem vai trò', 'system_role', 'Xem danh sách và chi tiết vai trò'),
    ('system_role:create', 'Tạo vai trò', 'system_role', 'Tạo vai trò mới'),
    ('system_role:update', 'Cập nhật vai trò', 'system_role', 'Cập nhật thông tin và quyền của vai trò'),
    ('system_role:delete', 'Xóa vai trò', 'system_role', 'Xóa mềm vai trò không còn được sử dụng'),

    ('system_user:read', 'Xem người dùng', 'system_user', 'Xem danh sách và chi tiết người dùng'),
    ('system_user:create', 'Tạo người dùng', 'system_user', 'Tạo tài khoản người dùng'),
    ('system_user:update', 'Cập nhật người dùng', 'system_user', 'Cập nhật thông tin và phân công người dùng'),
    ('system_user:delete', 'Vô hiệu hóa người dùng', 'system_user', 'Vô hiệu hóa tài khoản người dùng'),
    ('system_user:reset_password', 'Đặt lại mật khẩu', 'system_user', 'Cấp mật khẩu tạm và yêu cầu đổi mật khẩu'),

    ('department:read', 'Xem đơn vị', 'department', 'Xem danh sách và cây đơn vị'),
    ('department:create', 'Tạo đơn vị', 'department', 'Tạo đơn vị hoặc bộ phận'),
    ('department:update', 'Cập nhật đơn vị', 'department', 'Cập nhật thông tin hoặc đơn vị cha'),
    ('department:delete', 'Xóa đơn vị', 'department', 'Xóa mềm đơn vị không còn đơn vị con hoặc người dùng'),

    ('audit_log:read', 'Tra cứu nhật ký', 'audit_log', 'Tra cứu và xem chi tiết nhật ký hệ thống'),
    ('audit_log:export', 'Xuất nhật ký', 'audit_log', 'Xuất nhật ký theo điều kiện lọc'),

    ('profile:read', 'Xem thông tin cá nhân', 'profile', 'Xem thông tin cá nhân, vai trò và đơn vị'),
    ('profile:update', 'Cập nhật thông tin cá nhân', 'profile', 'Cập nhật thông tin cá nhân của chính mình'),
    ('auth:change_password', 'Đổi mật khẩu', 'auth', 'Đổi mật khẩu sau khi xác minh mật khẩu hiện tại'),

    ('document_type:read', 'Xem loại tài liệu', 'document_type', 'Xem danh mục loại tài liệu kỹ thuật'),
    ('document_type:create', 'Tạo loại tài liệu', 'document_type', 'Tạo loại tài liệu kỹ thuật'),
    ('document_type:update', 'Cập nhật loại tài liệu', 'document_type', 'Cập nhật loại tài liệu kỹ thuật'),
    ('document_type:delete', 'Xóa loại tài liệu', 'document_type', 'Xóa loại tài liệu kỹ thuật'),

    ('document:read', 'Xem tài liệu kỹ thuật', 'document', 'Tra cứu và xem tài liệu kỹ thuật'),
    ('document:create', 'Tạo tài liệu kỹ thuật', 'document', 'Tạo tài liệu kỹ thuật'),
    ('document:update', 'Cập nhật tài liệu kỹ thuật', 'document', 'Cập nhật tài liệu kỹ thuật'),
    ('document:delete', 'Xóa tài liệu kỹ thuật', 'document', 'Xóa mềm tài liệu kỹ thuật'),
    ('document_file:read', 'Xem tệp tài liệu', 'document_file', 'Xem hoặc tải tệp tài liệu kỹ thuật'),
    ('document_file:create', 'Tải tệp tài liệu', 'document_file', 'Tải tệp lên tài liệu kỹ thuật'),
    ('document_file:delete', 'Xóa tệp tài liệu', 'document_file', 'Xóa tệp tài liệu kỹ thuật'),

    ('wmd_group:read', 'Xem nhóm VKHDHL', 'wmd_group', 'Xem nhóm phân loại VKHDHL'),
    ('wmd_group:create', 'Tạo nhóm VKHDHL', 'wmd_group', 'Tạo nhóm phân loại VKHDHL'),
    ('wmd_group:update', 'Cập nhật nhóm VKHDHL', 'wmd_group', 'Cập nhật nhóm phân loại VKHDHL'),
    ('wmd_group:delete', 'Xóa nhóm VKHDHL', 'wmd_group', 'Xóa nhóm phân loại VKHDHL'),
    ('wmd_type:read', 'Xem loại VKHDHL', 'wmd_type', 'Xem loại VKHDHL'),
    ('wmd_type:create', 'Tạo loại VKHDHL', 'wmd_type', 'Tạo loại VKHDHL'),
    ('wmd_type:update', 'Cập nhật loại VKHDHL', 'wmd_type', 'Cập nhật loại VKHDHL'),
    ('wmd_type:delete', 'Xóa loại VKHDHL', 'wmd_type', 'Xóa loại VKHDHL'),

    ('dual_use_group:read', 'Xem nhóm hàng hóa lưỡng dụng', 'dual_use_group', 'Xem nhóm hàng hóa lưỡng dụng'),
    ('dual_use_group:create', 'Tạo nhóm hàng hóa lưỡng dụng', 'dual_use_group', 'Tạo nhóm hàng hóa lưỡng dụng'),
    ('dual_use_group:update', 'Cập nhật nhóm hàng hóa lưỡng dụng', 'dual_use_group', 'Cập nhật nhóm hàng hóa lưỡng dụng'),
    ('dual_use_group:delete', 'Xóa nhóm hàng hóa lưỡng dụng', 'dual_use_group', 'Xóa nhóm hàng hóa lưỡng dụng'),
    ('dual_use_good:read', 'Xem hàng hóa lưỡng dụng', 'dual_use_good', 'Tra cứu hàng hóa lưỡng dụng'),
    ('dual_use_good:create', 'Tạo hàng hóa lưỡng dụng', 'dual_use_good', 'Tạo hàng hóa lưỡng dụng'),
    ('dual_use_good:update', 'Cập nhật hàng hóa lưỡng dụng', 'dual_use_good', 'Cập nhật hàng hóa lưỡng dụng'),
    ('dual_use_good:delete', 'Xóa hàng hóa lưỡng dụng', 'dual_use_good', 'Xóa hàng hóa lưỡng dụng'),

    ('country:read', 'Xem quốc gia', 'country', 'Xem danh mục quốc gia'),
    ('country:create', 'Tạo quốc gia', 'country', 'Tạo quốc gia'),
    ('country:update', 'Cập nhật quốc gia', 'country', 'Cập nhật quốc gia'),
    ('country:delete', 'Xóa quốc gia', 'country', 'Xóa quốc gia'),
    ('legal_doc_type:read', 'Xem loại văn bản pháp luật', 'legal_doc_type', 'Xem loại văn bản pháp luật'),
    ('legal_doc_type:create', 'Tạo loại văn bản pháp luật', 'legal_doc_type', 'Tạo loại văn bản pháp luật'),
    ('legal_doc_type:update', 'Cập nhật loại văn bản pháp luật', 'legal_doc_type', 'Cập nhật loại văn bản pháp luật'),
    ('legal_doc_type:delete', 'Xóa loại văn bản pháp luật', 'legal_doc_type', 'Xóa loại văn bản pháp luật'),
    ('issuing_authority:read', 'Xem cơ quan ban hành', 'issuing_authority', 'Xem cơ quan ban hành'),
    ('issuing_authority:create', 'Tạo cơ quan ban hành', 'issuing_authority', 'Tạo cơ quan ban hành'),
    ('issuing_authority:update', 'Cập nhật cơ quan ban hành', 'issuing_authority', 'Cập nhật cơ quan ban hành'),
    ('issuing_authority:delete', 'Xóa cơ quan ban hành', 'issuing_authority', 'Xóa cơ quan ban hành'),
    ('legal_document:read', 'Xem văn bản pháp luật', 'legal_document', 'Tra cứu và xem văn bản pháp luật'),
    ('legal_document:create', 'Tạo văn bản pháp luật', 'legal_document', 'Tạo văn bản pháp luật'),
    ('legal_document:update', 'Cập nhật văn bản pháp luật', 'legal_document', 'Cập nhật văn bản pháp luật'),
    ('legal_document:delete', 'Xóa văn bản pháp luật', 'legal_document', 'Xóa mềm văn bản pháp luật'),
    ('legal_document_file:read', 'Xem tệp văn bản pháp luật', 'legal_document_file', 'Xem hoặc tải tệp văn bản pháp luật'),
    ('legal_document_file:create', 'Tải tệp văn bản pháp luật', 'legal_document_file', 'Tải tệp lên văn bản pháp luật'),
    ('legal_document_file:delete', 'Xóa tệp văn bản pháp luật', 'legal_document_file', 'Xóa tệp văn bản pháp luật'),

    ('designated_entity:read', 'Xem đối tượng bị chỉ định', 'designated_entity', 'Xem danh sách và chi tiết đối tượng bị chỉ định'),
    ('designated_entity:create', 'Tạo đối tượng bị chỉ định', 'designated_entity', 'Tạo đối tượng bị chỉ định'),
    ('designated_entity:update', 'Cập nhật đối tượng bị chỉ định', 'designated_entity', 'Cập nhật đối tượng bị chỉ định'),
    ('designated_entity:delete', 'Xóa đối tượng bị chỉ định', 'designated_entity', 'Xóa mềm đối tượng bị chỉ định')
ON CONFLICT (code) DO UPDATE
SET name = EXCLUDED.name,
    module = EXCLUDED.module,
    description = EXCLUDED.description;

-- +goose Down
DELETE FROM permissions
WHERE code IN (
    'system_role:read','system_role:create','system_role:update','system_role:delete',
    'system_user:read','system_user:create','system_user:update','system_user:delete','system_user:reset_password',
    'department:read','department:create','department:update','department:delete',
    'audit_log:read','audit_log:export','profile:read','profile:update','auth:change_password',
    'document_type:read','document_type:create','document_type:update','document_type:delete',
    'document:read','document:create','document:update','document:delete',
    'document_file:read','document_file:create','document_file:delete',
    'wmd_group:read','wmd_group:create','wmd_group:update','wmd_group:delete',
    'wmd_type:read','wmd_type:create','wmd_type:update','wmd_type:delete',
    'dual_use_group:read','dual_use_group:create','dual_use_group:update','dual_use_group:delete',
    'dual_use_good:read','dual_use_good:create','dual_use_good:update','dual_use_good:delete',
    'country:read','country:create','country:update','country:delete',
    'legal_doc_type:read','legal_doc_type:create','legal_doc_type:update','legal_doc_type:delete',
    'issuing_authority:read','issuing_authority:create','issuing_authority:update','issuing_authority:delete',
    'legal_document:read','legal_document:create','legal_document:update','legal_document:delete',
    'legal_document_file:read','legal_document_file:create','legal_document_file:delete',
    'designated_entity:read','designated_entity:create','designated_entity:update','designated_entity:delete'
);
