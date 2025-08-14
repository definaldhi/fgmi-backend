-- MEMBERS
CREATE TABLE IF NOT EXISTS members (
  member_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  full_name varchar(255) NOT NULL,
  email varchar(255) NOT NULL UNIQUE,
  phone_number varchar(50),
  segment varchar(50) NOT NULL CHECK (segment IN ('Student','Fresh Graduate','Professional')),
  institution varchar(255),
  interest_areas text, -- bisa simpan comma-separated atau JSON jika mau
  membership_package varchar(50) CHECK (membership_package IN ('Basic','Intermediate','Advanced')),
  join_date timestamptz DEFAULT now(),
  status varchar(20) DEFAULT 'Active' CHECK (status IN ('Active','Inactive')),
  created_at timestamptz DEFAULT now(),
  updated_at timestamptz DEFAULT now()
);

-- PROGRAMS
CREATE TABLE IF NOT EXISTS programs (
  program_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  program_name varchar(255) NOT NULL,
  category varchar(50) NOT NULL CHECK (category IN ('Webinar','Bootcamp','Training','Other')),
  description text,
  start_date timestamptz,
  end_date timestamptz,
  status varchar(50) DEFAULT 'Active' CHECK (status IN ('Active','Closed')),
  created_at timestamptz DEFAULT now(),
  updated_at timestamptz DEFAULT now()
);

-- PROGRAM REGISTRATIONS
CREATE TABLE IF NOT EXISTS program_registrations (
  registration_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  member_id uuid REFERENCES members(member_id) ON DELETE SET NULL,
  program_id uuid NOT NULL REFERENCES programs(program_id) ON DELETE CASCADE,
  program_package varchar(50),
  registered_at timestamptz DEFAULT now(),
  source varchar(20) CHECK (source IN ('Member','Non-Member'))
);
CREATE INDEX IF NOT EXISTS idx_program_registrations_member_id ON program_registrations(member_id);
CREATE INDEX IF NOT EXISTS idx_program_registrations_program_id ON program_registrations(program_id);

-- PAYMENTS
CREATE TABLE IF NOT EXISTS payments (
  payment_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  order_id varchar(100) NOT NULL UNIQUE,
  email varchar(255) NOT NULL,
  member_id uuid REFERENCES members(member_id) ON DELETE SET NULL,
  registration_id uuid REFERENCES program_registrations(registration_id) ON DELETE SET NULL,
  amount bigint NOT NULL,
  currency varchar(10) DEFAULT 'IDR',
  method varchar(50) CHECK (method IN ('QRIS')),
  gateway varchar(50) CHECK (gateway IN ('Midtrans')),
  gateway_transaction_id varchar(255),
  status varchar(50) CHECK (status IN ('Success','Pending','Expired','Failed')) NOT NULL,
  raw_payload jsonb,
  paid_at timestamptz,
  created_at timestamptz DEFAULT now(),
  updated_at timestamptz DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payments_order_id ON payments(order_id);

CREATE TABLE IF NOT EXISTS membership_packages (
  package_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  package_name varchar(50) NOT NULL UNIQUE,
  price bigint NOT NULL,
  description text,
  created_at timestamptz DEFAULT now(),
  updated_at timestamptz DEFAULT now()
);

ALTER TABLE members
DROP COLUMN membership_package;

ALTER TABLE members
ADD COLUMN membership_package_id uuid REFERENCES membership_packages(package_id) ON DELETE SET NULL;

INSERT INTO membership_packages (package_name, price, description)
VALUES
('Basic', 40000, 'Basic membership package'),
('Intermediate', 60000, 'Intermediate membership package'),
('Advanced', 100000, 'Advanced membership package');

