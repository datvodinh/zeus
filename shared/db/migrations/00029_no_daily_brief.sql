-- +goose Up
-- The daily brief is gone: drop what the broker kept to post it once a day (the day and the words of each
-- project's last one).
DELETE FROM settings WHERE key LIKE 'brief.last.%' OR key LIKE 'brief.said.%';

-- +goose Down
SELECT 1;
