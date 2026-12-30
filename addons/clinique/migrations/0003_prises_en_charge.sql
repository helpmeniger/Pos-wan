-- Clinique 1.4 : prises en charge configurables (assurances, mutuelles, employeurs, gratuités, indigents)

CREATE TABLE IF NOT EXISTS clinic_coverages (
  id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  kind VARCHAR(20) NOT NULL DEFAULT 'assurance',
  rate DECIMAL(5,2) NOT NULL DEFAULT 100,
  ceiling DECIMAL(15,2) NULL,
  age_max_months INT UNSIGNED NULL,
  sex CHAR(1) NULL,
  acts_scope VARCHAR(10) NOT NULL DEFAULT 'all',
  proof VARCHAR(150) NULL,
  note VARCHAR(255) NULL,
  active TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_cc_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS clinic_coverage_acts (
  coverage_id INT UNSIGNED NOT NULL,
  act_id INT UNSIGNED NOT NULL,
  PRIMARY KEY (coverage_id, act_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE clinic_patients
  ADD COLUMN coverage_id INT UNSIGNED NULL,
  ADD COLUMN coverage_ref VARCHAR(60) NULL,
  ADD COLUMN coverage_until DATE NULL;

ALTER TABLE clinic_bills
  ADD COLUMN coverage_id INT UNSIGNED NULL,
  ADD COLUMN coverage_kind VARCHAR(20) NULL,
  ADD COLUMN coverage_ref VARCHAR(60) NULL;

ALTER TABLE clinic_bill_items ADD COLUMN covered DECIMAL(15,2) NOT NULL DEFAULT 0;

-- Modèles de gratuité, désactivés : à adapter (taux, actes couverts) et à activer dans Paramètres → Prises en charge
INSERT IGNORE INTO clinic_coverages (name, kind, rate, age_max_months, sex, proof, note, active) VALUES
  ('Gratuité enfants de 0 à 5 ans', 'gratuite', 100, 59, NULL, 'Carnet de santé ou acte de naissance', 'Modèle à adapter : actes couverts et taux selon la convention applicable.', 0),
  ('Gratuité femmes enceintes', 'gratuite', 100, NULL, 'F', 'Carnet de CPN', 'Modèle à adapter : CPN, accouchement, césarienne selon la convention applicable.', 0),
  ('Indigent (prise en charge par la clinique)', 'indigent', 100, NULL, NULL, 'Décision du responsable', 'Soins offerts : ils ne sont réclamés à personne.', 0);
