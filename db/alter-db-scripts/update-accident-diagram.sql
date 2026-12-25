-- Перезаполнение accident_diagram ссылками на стоковые изображения (picsum.photos).
-- Каждой схеме — своя картинка (seed = id_diagram), размер 800x600.
UPDATE accident_diagram
SET accident_description = 'https://picsum.photos/seed/diagram-' || id_diagram || '/800/600';
