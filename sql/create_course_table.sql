-- 创建课程表
CREATE TABLE IF NOT EXISTS courses (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL COMMENT '课程标题',
    content TEXT COMMENT '课程内容',
    description TEXT COMMENT '课程简介',
    price DECIMAL(10, 2) NOT NULL DEFAULT 0.00 COMMENT '课程价格',
    type VARCHAR(50) NOT NULL COMMENT '课程类型',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '修改时间',
    created_by VARCHAR(100) COMMENT '创建人',
    updated_by VARCHAR(100) COMMENT '修改人',
    status SMALLINT DEFAULT 1 COMMENT '状态：1-启用，0-禁用',
    deleted_at TIMESTAMP NULL COMMENT '删除时间（软删除）'
);

-- 创建索引
CREATE INDEX idx_courses_type ON courses(type);
CREATE INDEX idx_courses_status ON courses(status);
CREATE INDEX idx_courses_created_at ON courses(created_at);
CREATE INDEX idx_courses_deleted_at ON courses(deleted_at);

-- 创建更新时间自动更新触发器函数
CREATE OR REPLACE FUNCTION update_courses_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 创建触发器
CREATE TRIGGER trigger_update_courses_updated_at
    BEFORE UPDATE ON courses
    FOR EACH ROW
    EXECUTE FUNCTION update_courses_updated_at();

-- 添加表注释
COMMENT ON TABLE courses IS '课程表';
COMMENT ON COLUMN courses.id IS '课程ID';
COMMENT ON COLUMN courses.title IS '课程标题';
COMMENT ON COLUMN courses.content IS '课程内容';
COMMENT ON COLUMN courses.description IS '课程简介';
COMMENT ON COLUMN courses.price IS '课程价格';
COMMENT ON COLUMN courses.type IS '课程类型';
COMMENT ON COLUMN courses.created_at IS '创建时间';
COMMENT ON COLUMN courses.updated_at IS '修改时间';
COMMENT ON COLUMN courses.created_by IS '创建人';
COMMENT ON COLUMN courses.updated_by IS '修改人';
COMMENT ON COLUMN courses.status IS '状态：1-启用，0-禁用';
COMMENT ON COLUMN courses.deleted_at IS '删除时间（软删除）';

