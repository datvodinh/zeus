-- +goose Up
-- What you wrote about a computer when you asked for its setup code: it becomes the computer's description when it joins.
ALTER TABLE setup_codes ADD COLUMN description text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE setup_codes DROP COLUMN description;
