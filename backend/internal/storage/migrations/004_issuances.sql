UPDATE magic_tokens SET mailbox = regexp_replace(email, '\+[^@]*@', '@');

CREATE TABLE link_issuances (
    email      TEXT NOT NULL,
    mailbox    TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX link_issuances_email_created_at ON link_issuances (email, created_at);
CREATE INDEX link_issuances_mailbox_created_at ON link_issuances (mailbox, created_at);

INSERT INTO link_issuances (email, mailbox, created_at)
SELECT email, mailbox, created_at FROM magic_tokens;
