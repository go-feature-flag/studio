-- Demo data for the root compose.yaml, loaded once Studio has created the schema.
-- Only seeds an empty database, so changes made in the UI survive a restart.
-- The relay proxy secret and API key are demo values, not for production.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM companies) THEN
        RETURN;
    END IF;

    INSERT INTO companies (id, display_name, relay_proxy_secret, relay_proxy_secret_created_at)
    VALUES ('01a2324c-8922-78bd-baf0-99274dc84b1a', 'GOFF', 'goff_rp_demo_only_not_for_production', NOW());
    -- The relay-proxy service's published port, so the code samples work as copied. Dynamic SQL:
    -- images before migration 0008 have no relay_proxy_url column.
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name = 'companies' AND column_name = 'relay_proxy_url') THEN
        EXECUTE 'UPDATE companies SET relay_proxy_url = $1 WHERE id = $2'
            USING 'http://localhost:1031', '01a2324c-8922-78bd-baf0-99274dc84b1a'::uuid;
    END IF;

    -- oidc_sub is the Keycloak id of admin@local (keycloak-realm.json): the first login updates this row.
    INSERT INTO users (id, email, name, oidc_sub, is_super_admin, company_id, company_role)
    VALUES ('01a2324c-7a47-7244-a51c-534abcb62465', 'admin@local.io', 'Admin Local',
            'ff0c0ba4-b6b4-4e87-9302-1bdb528eaaff', TRUE, '01a2324c-8922-78bd-baf0-99274dc84b1a', 'admin');

    INSERT INTO teams (id, name, company_id)
    VALUES ('01a2324c-8bdf-7fae-88fc-f220a0fa4407', 'GOFF-team', '01a2324c-8922-78bd-baf0-99274dc84b1a');
    INSERT INTO team_members (team_id, user_id, role)
    VALUES ('01a2324c-8bdf-7fae-88fc-f220a0fa4407', '01a2324c-7a47-7244-a51c-534abcb62465', 'admin');

    INSERT INTO flagsets (id, team_id, name)
    VALUES ('01a2324c-8ea0-739c-92aa-08095220b607', '01a2324c-8bdf-7fae-88fc-f220a0fa4407', 'default-flagset');
    INSERT INTO flagset_api_keys (flagset_id, label, api_key, created_by)
    VALUES ('01a2324c-8ea0-739c-92aa-08095220b607', 'default', 'goff_demo_api_key',
            '01a2324c-7a47-7244-a51c-534abcb62465');

    -- fk_flags_current_version needs the version first: insert the flag, its version, then point at it.
    INSERT INTO flags (id, flagset_id, name, updated_by_name)
    VALUES ('01a2324c-9416-7e39-a4f1-233cbc4b03e9', '01a2324c-8ea0-739c-92aa-08095220b607',
            'my-first-feature-flag', 'Admin Local');
    INSERT INTO flag_versions (id, flag_id, version_number, payload, created_by)
    VALUES ('01a2324c-9419-767f-89bc-5474560fd7ff', '01a2324c-9416-7e39-a4f1-233cbc4b03e9', 1,
            '{"variations":{"enabled":true,"disabled":false},"defaultRule":{"variation":"disabled"},"metadata":{"flagType":"boolean"}}',
            '01a2324c-7a47-7244-a51c-534abcb62465');
    UPDATE flags SET current_version_id = '01a2324c-9419-767f-89bc-5474560fd7ff'
    WHERE id = '01a2324c-9416-7e39-a4f1-233cbc4b03e9';
END
$$;
