-- Comprobaciones tras el saneamiento: cada línea es "comprobación|nº de fallos"; todo debe dar 0.
-- Necesita el CSV del seed en /tmp/biblioteca.csv dentro del contenedor.
CREATE TEMP TABLE seed (n SERIAL, titol TEXT, autor TEXT, prestatge TEXT, posicio TEXT, habitacio TEXT, tipus TEXT, editorial TEXT, idioma TEXT, notes TEXT, extra TEXT);
\copy seed (titol, autor, prestatge, posicio, habitacio, tipus, editorial, idioma, notes, extra) FROM '/tmp/biblioteca.csv' WITH (FORMAT csv)

SELECT 'total distint de 952', abs(count(*) - 952) FROM books;

SELECT 'espais sobrants', count(*) FROM books
WHERE EXISTS (SELECT 1 FROM unnest(ARRAY[titol, autor, prestatge, posicio, habitacio, tipus, editorial, idioma, notes]) v WHERE v ~ '^\s|\s$');

SELECT 'idioma fora de llista', count(*) FROM books
WHERE idioma <> '' AND NOT string_to_array(idioma, ';') <@ ARRAY['Castellà','Català','Grec','Llatí','Anglès','Japonès','Italià','Asturià','Francès'];

SELECT 'tipus fora de llista', count(*) FROM books
WHERE tipus <> '' AND NOT string_to_array(tipus, ';') <@ ARRAY['Didàctic','Novel·la','Poesia','Assaig','Teatre','Còmic','Contes','Història','Retòrica','Diccionari','Diàlegs','Èpica','Apunts','Ciència-ficció','Biografia','Enciclopèdia','Divulgatiu','Documentació','Consulta','Llegenda','Articles','Epigrames','Religió','Epístola','Atlas','Catàleg','Dret','Diversos'];

SELECT 'ubicacions 0', count(*) FROM books WHERE '0' IN (habitacio, prestatge, posicio);

SELECT 'prestatge en dues habitacions', count(*) FROM
  (SELECT prestatge FROM books WHERE prestatge <> '' GROUP BY prestatge HAVING count(DISTINCT habitacio) > 1) p;

SELECT 'notes diferents del CSV', count(*) FROM books b JOIN seed s ON s.n = b.id
WHERE b.notes IS DISTINCT FROM regexp_replace(coalesce(s.notes, ''), '^\s+|\s+$', '', 'g');
