-- CreateUser
INSERT INTO users (email,created_at) VALUES ($1,$2) RETURNING id;

-- CreateCredentials
INSERT INTO local_credentials (user_id,password_hash) VALUES ($1,$2);

-- GetCredentials
SELECT c.user_id, c.password_hash FROM local_credentials c JOIN users u ON u.id=c.user_id WHERE u.email=$1;

-- GetUser
SELECT id,email,created_at FROM users WHERE id=$1;

-- LockCredentials
SELECT password_hash FROM local_credentials WHERE user_id=$1 FOR UPDATE;

-- OpenSession
INSERT INTO sessions (token_hash,user_id,expires_at) VALUES ($1,$2,$3);

-- RotateSession
UPDATE sessions SET token_hash=$1, expires_at=$2 WHERE token_hash=$3 AND revoked_at IS NULL AND expires_at>clock_timestamp() RETURNING user_id;

-- RevokeSession
UPDATE sessions SET revoked_at=COALESCE(revoked_at,clock_timestamp()) WHERE token_hash=$1;

-- ChangePassword
UPDATE local_credentials SET password_hash=$1 WHERE user_id=$2 AND password_hash=$3;

-- RevokeUserSessions
UPDATE sessions SET revoked_at=COALESCE(revoked_at,clock_timestamp()) WHERE user_id=$1;