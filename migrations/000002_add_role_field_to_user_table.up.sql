ALTER TABLE core.users
    ADD COLUMN IF NOT EXISTS role VARCHAR(25) NOT NULL default 'user' ;
