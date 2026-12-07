-- CreateUser
INSERT INTO users (email, password_hash, created_at)
SELECT $1/* email */::text, $2/* password_hash */::text, $3/* created_at */::timestamptz
RETURNING id;

-- GetCredentials
SELECT id, password_hash FROM users WHERE email = $1;

-- GetUser
SELECT id, email, created_at FROM users WHERE id = $1;
