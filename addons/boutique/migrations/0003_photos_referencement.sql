-- Boutique en ligne 1.3 : recherche par photo (empreintes apprises à partir des photos des fiches articles)
-- Une empreinte = 512 octets (MobileNet v2 projeté, même format que le module Reconnaissance par photo).
-- Les photos des clients ne sont jamais envoyées ni conservées : la comparaison se fait dans leur navigateur.

CREATE TABLE IF NOT EXISTS shop_photo_refs (
  id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  product_id INT UNSIGNED NOT NULL,
  vec VARBINARY(512) NOT NULL,
  model VARCHAR(20) NOT NULL DEFAULT 'mnv2-p512',
  variant VARCHAR(10) NOT NULL DEFAULT 'photo',   -- photo, miroir, zoom
  image_sig VARCHAR(255) NOT NULL,                -- photo de la fiche apprise (réapprise si elle change)
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_shopref_product (product_id),
  CONSTRAINT fk_shopref_product FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
