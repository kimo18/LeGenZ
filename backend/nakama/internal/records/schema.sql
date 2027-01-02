CREATE SCHEMA IF NOT EXISTS legenz;
CREATE TABLE IF NOT EXISTS legenz.profiles (
 id uuid PRIMARY KEY, tag text UNIQUE NOT NULL, name text NOT NULL,
 settings jsonb NOT NULL DEFAULT '{}', updated timestamptz NOT NULL DEFAULT now()
);
-- Unique six-character base-36 tags, formatted XXXX#XX. Never recycle a tag.
CREATE SEQUENCE IF NOT EXISTS legenz.friend_number MAXVALUE 2176782335;
CREATE OR REPLACE FUNCTION legenz.new_tag() RETURNS text AS $tag$
DECLARE
  n bigint := nextval('legenz.friend_number');
  digits text := '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ';
  tag text := '';
BEGIN
  FOR i IN 1..6 LOOP
    tag := substr(digits, (n % 36)::integer + 1, 1) || tag;
    n := n / 36;
  END LOOP;
  RETURN left(tag,4) || '#' || right(tag,2);
END;
$tag$ LANGUAGE plpgsql VOLATILE;
ALTER TABLE legenz.profiles ALTER COLUMN tag SET DEFAULT legenz.new_tag();
UPDATE legenz.profiles SET tag=legenz.new_tag() WHERE tag !~ '^[A-Z0-9]{4}#[A-Z0-9]{2}$';
CREATE TABLE IF NOT EXISTS legenz.questions (
 id text NOT NULL, version int NOT NULL, language text NOT NULL, status text NOT NULL,
 content jsonb NOT NULL, PRIMARY KEY(id,version)
);
CREATE TABLE IF NOT EXISTS legenz.receipts (
 match_id text PRIMARY KEY, result jsonb NOT NULL, created timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS legenz.history (
 id uuid NOT NULL, match_id text NOT NULL REFERENCES legenz.receipts,
 role int NOT NULL, champion text NOT NULL, outcome int NOT NULL, mastery int NOT NULL,
 PRIMARY KEY(id,match_id)
);
CREATE TABLE IF NOT EXISTS legenz.ranks (
 id uuid NOT NULL, season int NOT NULL, role int NOT NULL,
 games int NOT NULL, wins int NOT NULL, draws int NOT NULL, stars int NOT NULL,
 reached timestamptz NOT NULL DEFAULT now(), PRIMARY KEY(id,season,role)
);
CREATE TABLE IF NOT EXISTS legenz.mastery (
 id uuid NOT NULL, champion text NOT NULL, points int NOT NULL, PRIMARY KEY(id,champion)
);
CREATE TABLE IF NOT EXISTS legenz.inbox (
 sender uuid NOT NULL, recipient uuid NOT NULL, code text NOT NULL, sent timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(sender,recipient)
);
CREATE TABLE IF NOT EXISTS legenz.reports (
 id uuid NOT NULL, match_id text NOT NULL, detail text NOT NULL, created timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(id,match_id)
);
CREATE TABLE IF NOT EXISTS legenz.notes (
 sender uuid NOT NULL, recipient uuid NOT NULL, body text NOT NULL, sent timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(sender,recipient,sent)
);
CREATE INDEX IF NOT EXISTS notes_recipient ON legenz.notes(recipient,sent DESC);
