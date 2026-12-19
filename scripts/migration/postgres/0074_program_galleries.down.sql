-- Revalidation refuses a downgrade with large albums. Never trim existing photos.
ALTER TABLE p_community_program
 DROP CONSTRAINT p_community_program_images_check,
 ADD CONSTRAINT p_community_program_images_check
 CHECK (jsonb_typeof(images) = 'array' AND jsonb_array_length(images) <= 20);
