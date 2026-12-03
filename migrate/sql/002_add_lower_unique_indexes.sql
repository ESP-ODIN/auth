-- ODIN-241 : index uniques insensibles à la casse sur email et username.
-- Les anciens index (user_email_key, user_username_key) comparent en respectant
-- la casse, ce qui autorise des doublons comme "Test@mail.com" / "test@mail.com".

-- 1. Supprimer les anciennes contraintes sensibles à la casse
ALTER TABLE public."user" DROP CONSTRAINT IF EXISTS user_email_key;
ALTER TABLE public."user" DROP CONSTRAINT IF EXISTS user_username_key;

-- 2. Créer les nouveaux index uniques insensibles à la casse
CREATE UNIQUE INDEX user_email_lower_idx ON public."user" (LOWER(email));
CREATE UNIQUE INDEX user_username_lower_idx ON public."user" (LOWER(username));
