-- Module Marwa Zakat al-Mal : éléments saisis à la main, calculs arrêtés, versements

CREATE TABLE IF NOT EXISTS zakat_lignes (
  id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  kind ENUM('liquidite','marchandise','creance','dette','immobilisation') NOT NULL,
  label VARCHAR(150) NOT NULL,
  amount DECIMAL(15,2) NOT NULL DEFAULT 0,
  note VARCHAR(255) NULL,
  active TINYINT(1) NOT NULL DEFAULT 1,
  user_id INT UNSIGNED NULL,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS zakat_calculs (
  id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  number VARCHAR(30) NOT NULL UNIQUE,
  calc_date DATE NOT NULL,
  hawl_start DATE NOT NULL,
  hawl_end DATE NOT NULL,
  annee ENUM('lunaire','solaire') NOT NULL,
  nisab_base ENUM('or','argent') NOT NULL,
  gram_price DECIMAL(15,2) NULL,
  nisab DECIMAL(15,2) NULL,
  liquidites DECIMAL(15,2) NOT NULL,
  marchandises DECIMAL(15,2) NOT NULL,
  creances DECIMAL(15,2) NOT NULL,
  dettes DECIMAL(15,2) NOT NULL,
  riba DECIMAL(15,2) NOT NULL DEFAULT 0,
  base DECIMAL(15,2) NOT NULL,
  rate DECIMAL(7,5) NOT NULL,
  zakat_due DECIMAL(15,2) NOT NULL,
  chiffre_affaires DECIMAL(15,2) NOT NULL DEFAULT 0,
  details LONGTEXT NOT NULL,
  note VARCHAR(255) NULL,
  user_id INT UNSIGNED NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_zc_date (calc_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS zakat_versements (
  id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  calcul_id INT UNSIGNED NOT NULL,
  amount DECIMAL(15,2) NOT NULL,
  paid_on DATE NOT NULL,
  categorie VARCHAR(20) NOT NULL,
  beneficiaire VARCHAR(150) NULL,
  method VARCHAR(20) NOT NULL DEFAULT 'cash',
  expense_id INT UNSIGNED NULL,
  note VARCHAR(255) NULL,
  user_id INT UNSIGNED NOT NULL,
  cancelled_at DATETIME NULL,
  cancelled_by INT UNSIGNED NULL,
  cancel_reason VARCHAR(255) NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_zv_calcul (calcul_id),
  CONSTRAINT fk_zv_calcul FOREIGN KEY (calcul_id) REFERENCES zakat_calculs(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT IGNORE INTO sequences (name, prefix, next_value, year) VALUES ('zakat', 'ZK', 1, YEAR(CURDATE()));
