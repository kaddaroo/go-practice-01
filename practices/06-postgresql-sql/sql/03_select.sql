SELECT p.id, p.name, p.created_at FROM projects p
ORDER BY p.id;

SELECT t.id, t.project_id, t.title, t.status, t.priority FROM tasks t
ORDER BY t.id;

SELECT t.id, t.title, t.priority FROM tasks t
WHERE t.status = 'new' AND t.priority >= 2
ORDER BY t.priority DESC, t.id;

SELECT t.id, t.title, p.name AS project_name, t.status, t.priority FROM tasks t
JOIN projects p ON t.project_id = p.id
ORDER BY p.name, t.id;

SELECT p.name, COUNT(t.id) AS tasks_total
FROM projects p
LEFT JOIN tasks t ON p.id = t.project_id
GROUP BY p.id, p.name
ORDER BY p.name;