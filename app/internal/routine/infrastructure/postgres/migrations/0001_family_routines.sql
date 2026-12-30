CREATE TABLE family_routines (
    id          uuid PRIMARY KEY,
    family      text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE routine_members (
    routine_id  uuid NOT NULL REFERENCES family_routines ON DELETE CASCADE,
    key         text NOT NULL,
    position    int  NOT NULL,
    name        text NOT NULL,
    PRIMARY KEY (routine_id, key)
);

CREATE TABLE routine_groups (
    routine_id  uuid   NOT NULL REFERENCES family_routines ON DELETE CASCADE,
    key         text   NOT NULL,
    position    int    NOT NULL,
    members     text[] NOT NULL,
    PRIMARY KEY (routine_id, key)
);

CREATE TABLE routine_blocks (
    routine_id   uuid NOT NULL REFERENCES family_routines ON DELETE CASCADE,
    key          text NOT NULL,
    position     int  NOT NULL,
    name         text NOT NULL,
    start_minute int  NOT NULL,
    end_minute   int  NOT NULL CHECK (end_minute > start_minute),
    PRIMARY KEY (routine_id, key)
);

CREATE TABLE routine_dimensions (
    routine_id     uuid NOT NULL REFERENCES family_routines ON DELETE CASCADE,
    key            text NOT NULL,
    position       int  NOT NULL,
    name           text NOT NULL,
    default_option text NOT NULL,
    PRIMARY KEY (routine_id, key)
);

CREATE TABLE routine_dimension_options (
    routine_id    uuid NOT NULL,
    dimension_key text NOT NULL,
    key           text NOT NULL,
    position      int  NOT NULL,
    name          text NOT NULL,
    PRIMARY KEY (routine_id, dimension_key, key),
    FOREIGN KEY (routine_id, dimension_key) REFERENCES routine_dimensions ON DELETE CASCADE
);

CREATE TABLE routine_dimension_changes (
    routine_id    uuid NOT NULL,
    dimension_key text NOT NULL,
    position      int  NOT NULL,
    from_date     date NOT NULL,
    option_key    text NOT NULL,
    PRIMARY KEY (routine_id, dimension_key, position),
    FOREIGN KEY (routine_id, dimension_key) REFERENCES routine_dimensions ON DELETE CASCADE
);

-- As colunas de condição se repetem em variações e dias especiais; nulo não restringe.
CREATE TABLE routine_variations (
    routine_id          uuid  NOT NULL REFERENCES family_routines ON DELETE CASCADE,
    key                 text  NOT NULL,
    position            int   NOT NULL,
    priority            int   NOT NULL,
    weekdays            int[],
    modes               jsonb,
    valid_from          date,
    valid_until         date,
    monthly_weekday     int,
    monthly_ordinal     int,
    monthly_days_before int[],
    PRIMARY KEY (routine_id, key)
);

CREATE TABLE routine_block_plans (
    routine_id    uuid NOT NULL,
    variation_key text NOT NULL,
    block_key     text NOT NULL,
    position      int  NOT NULL,
    PRIMARY KEY (routine_id, variation_key, block_key),
    FOREIGN KEY (routine_id, variation_key) REFERENCES routine_variations ON DELETE CASCADE,
    FOREIGN KEY (routine_id, block_key) REFERENCES routine_blocks ON DELETE CASCADE
);

CREATE TABLE routine_plan_items (
    routine_id    uuid    NOT NULL,
    variation_key text    NOT NULL,
    block_key     text    NOT NULL,
    kind          text    NOT NULL CHECK (kind IN ('activity', 'idea', 'card')),
    position      int     NOT NULL,
    participants  text[]  NOT NULL,
    start_minute  int,
    end_minute    int,
    title         text    NOT NULL,
    detail        text    NOT NULL,
    illustration  text    NOT NULL,
    highlighted   boolean NOT NULL,
    PRIMARY KEY (routine_id, variation_key, block_key, kind, position),
    FOREIGN KEY (routine_id, variation_key, block_key) REFERENCES routine_block_plans ON DELETE CASCADE,
    CHECK ((kind = 'activity') = (start_minute IS NOT NULL AND end_minute IS NOT NULL))
);

CREATE TABLE routine_occasions (
    routine_id          uuid  NOT NULL REFERENCES family_routines ON DELETE CASCADE,
    key                 text  NOT NULL,
    position            int   NOT NULL,
    priority            int   NOT NULL,
    title               text  NOT NULL,
    detail              text  NOT NULL,
    illustration        text  NOT NULL,
    weekdays            int[],
    modes               jsonb,
    valid_from          date,
    valid_until         date,
    monthly_weekday     int,
    monthly_ordinal     int,
    monthly_days_before int[],
    PRIMARY KEY (routine_id, key)
);
