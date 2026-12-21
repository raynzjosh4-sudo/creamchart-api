CREATE TABLE IF NOT EXISTS public.email_otps (
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  email text NOT NULL,
  purpose text NOT NULL DEFAULT 'signup',
  code text NOT NULL,
  verified boolean NOT NULL DEFAULT false,
  expires_at timestamp with time zone NOT NULL,
  created_at timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT email_otps_pkey PRIMARY KEY (id),
  CONSTRAINT email_otps_email_purpose_key UNIQUE (email, purpose)
);

ALTER TABLE public.email_otps ENABLE ROW LEVEL SECURITY;
