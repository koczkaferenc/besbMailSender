CREATE TABLE posta (
  id serial,
  filename varchar(128) NOT NULL,
  cimek varchar(512) NOT NULL,
  statusz integer DEFAULT 1,
  datum datetime DEFAULT NULL,
  probak integer NOT NULL default 0,
  Primary Key(id)
);

CREATE TABLE postanaplo (
  id serial,
  kuldemeny_id integer NOT NULL references posta.id,
  hibakod integer NOT NULL,
  leiras varchar(1024) DEFAULT NULL,
  datum datetime NOT NULL DEFAULT now(),
  Primary Key(id)
);

INSERT INTO posta ( filename, cimek ) VALUES ('teszt.pdf', 'info@linux-szerver.h; nagy.agi.1965@gmail.com');