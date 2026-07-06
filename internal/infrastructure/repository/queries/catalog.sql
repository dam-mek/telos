-- name: ListExpenseCategories :many
-- Справочник категорий трат для форм ввода (визард бота, веб-формы).
SELECT id, name, necessity, carry, description
FROM expense_categories
ORDER BY necessity DESC, id;

-- name: ListExpenseSubcategories :many
SELECT id, expense_category_id, name, description
FROM expense_subcategories
ORDER BY expense_category_id, id;

-- name: ListTags :many
SELECT id, name, description
FROM tags
ORDER BY id;
