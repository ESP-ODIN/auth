-- ODIN-260 : ON DELETE CASCADE sur password_reset_token → user.
-- refresh_tokens et email_change_token sont déjà en CASCADE.
ALTER TABLE public.password_reset_token
    DROP CONSTRAINT password_reset_token_user_id_fkey,
    ADD CONSTRAINT password_reset_token_user_id_fkey
        FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;
