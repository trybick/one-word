ALTER TABLE magic_tokens ADD COLUMN mailbox TEXT NOT NULL DEFAULT '';
UPDATE magic_tokens SET mailbox = regexp_replace(email, '\+[^@]*@', '@') WHERE mailbox = '';
ALTER TABLE magic_tokens ALTER COLUMN mailbox DROP DEFAULT;
CREATE INDEX magic_tokens_mailbox_created_at ON magic_tokens (mailbox, created_at);
