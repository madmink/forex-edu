package query

const GetUserByProviderAndProviderUserID = `
SELECT 
	u.id,
	u.email,
	u.display_name,
	u.avatar_url,
	u.is_active
FROM users u
JOIN auth_identities ai 
	ON ai.user_id = u.id
WHERE ai.provider = $1
  AND ai.provider_user_id = $2;
`

const GetUserByEmail = `
SELECT 
	id,
	email,
	is_active
FROM users
WHERE email = $1;
`

const InsertUser = `
INSERT INTO users (
	id,
	email,
	display_name,
	avatar_url,
	created_at,
	last_login_at,
	is_active
) VALUES (
	$1,
	$2,
	$3,
	$4,
	CURRENT_TIMESTAMP,
	CURRENT_TIMESTAMP,
	TRUE
);
`

const InsertAuthIdentity = `
INSERT INTO auth_identities (
	id,
	user_id,
	provider,
	provider_user_id,
	email_at_signup,
	created_at
) VALUES (
	$1,
	$2,
	$3,
	$4,
	$5,
	CURRENT_TIMESTAMP
);
`

const UpdateUserLastLoginAndProfile = `
UPDATE users
SET 
	last_login_at = CURRENT_TIMESTAMP,
	display_name  = $1,
	avatar_url    = $2
WHERE id = $3;
`
