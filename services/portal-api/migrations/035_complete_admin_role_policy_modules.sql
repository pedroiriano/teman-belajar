-- Forward-only: fill missing entries without replacing explicit grants/denials.
-- These modules were already managed by Portal Administrator before policy enforcement.
UPDATE app_role_policies
SET permissions = permissions
    || CASE WHEN permissions ? 'webinars' THEN '{}'::jsonb ELSE '{"webinars":["read","create","edit","review","publish","delete"]}'::jsonb END
    || CASE WHEN permissions ? 'banners' THEN '{}'::jsonb ELSE '{"banners":["read","create","edit","publish","delete"]}'::jsonb END
    || CASE WHEN permissions ? 'reports' THEN '{}'::jsonb ELSE '{"reports":["read"]}'::jsonb END,
    updated_at = NOW()
WHERE id IN ('portal-administrator', 'super-administrator') AND is_system = TRUE;
