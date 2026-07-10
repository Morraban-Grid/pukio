-- ============================================================
-- PUKIO - Sistema POS
-- Script 06: Simulacion Didactica de Errores con ALTER TABLE
-- Base de Datos: Oracle 21c XE
-- ============================================================
-- PROPOSITO (correccion del profesor):
--   Demostrar, de forma controlada y documentada, errores tipicos que
--   Oracle arroja al ejecutar sentencias ALTER TABLE sobre tablas que YA
--   contienen datos o restricciones activas. Cada caso incluye:
--     (a) la sentencia que FALLA a proposito,
--     (b) el error exacto que devuelve Oracle (ORA-#####),
--     (c) la explicacion de POR QUE falla,
--     (d) la correccion recomendada.
--
--   IMPORTANTE: Las sentencias que fallan estan ACTIVAS para poder
--   evidenciar el error en SQL Developer. Las correcciones estan
--   COMENTADAS para no alterar el esquema real de forma no deseada.
--   Ejecutar cada bloque de manera individual y observar el panel de errores.
-- ============================================================

ALTER SESSION SET CURRENT_SCHEMA = PUKIO_DB;

-- ------------------------------------------------------------
-- CASO 1: Agregar columna NOT NULL sin DEFAULT a una tabla con datos
-- ------------------------------------------------------------
-- La tabla PRODUCTOS ya tiene 8 filas sembradas en 02_insertar_datos.sql.
-- Oracle no puede dejar esas filas con un valor NULL en una columna NOT NULL.
ALTER TABLE PRODUCTOS ADD (UNIDAD_MEDIDA VARCHAR2(10) NOT NULL);
-- ERROR ESPERADO:
--   ORA-01758: table must be empty to add mandatory (NOT NULL) column
--   (ES) ORA-01758: la tabla debe estar vacia para anadir una columna obligatoria
-- CAUSA: al existir filas previas, no habria valor para la nueva columna
--        obligatoria, por lo que Oracle rechaza el ALTER.
-- CORRECCION (proveer un DEFAULT para las filas existentes):
--   ALTER TABLE PRODUCTOS ADD (UNIDAD_MEDIDA VARCHAR2(10) DEFAULT 'UND' NOT NULL);


-- ------------------------------------------------------------
-- CASO 2: Cambiar el tipo de dato de una columna que contiene datos
-- ------------------------------------------------------------
-- CLIENTES.NUMERO_DOC es VARCHAR2(20) y ya contiene datos ('00000000', etc.).
ALTER TABLE CLIENTES MODIFY (NUMERO_DOC NUMBER);
-- ERROR ESPERADO:
--   ORA-01439: column to be modified must be empty to change datatype
--   (ES) ORA-01439: la columna a modificar debe estar vacia para cambiar
--        el tipo de datos
-- CAUSA: Oracle no realiza conversion implicita masiva VARCHAR2 -> NUMBER
--        sobre una columna con filas; exige que este vacia.
-- CORRECCION (migracion segura en 4 pasos con columna temporal):
--   ALTER TABLE CLIENTES ADD (NUMERO_DOC_TMP NUMBER);
--   UPDATE CLIENTES SET NUMERO_DOC_TMP = TO_NUMBER(NUMERO_DOC);
--   ALTER TABLE CLIENTES DROP COLUMN NUMERO_DOC;
--   ALTER TABLE CLIENTES RENAME COLUMN NUMERO_DOC_TMP TO NUMERO_DOC;
--   (NOTA: en la practica conviene mantener NUMERO_DOC como VARCHAR2 por
--    los ceros a la izquierda del DNI/RUC; este caso es solo ilustrativo.)


-- ------------------------------------------------------------
-- CASO 3: Reducir la longitud de una columna por debajo de sus datos
-- ------------------------------------------------------------
-- PROVEEDORES.NOMBRE contiene 'Distribuidora El Sol S.A.C.' (28 caracteres).
ALTER TABLE PROVEEDORES MODIFY (NOMBRE VARCHAR2(20));
-- ERROR ESPERADO:
--   ORA-01441: cannot decrease column length because some value is too big
--   (ES) ORA-01441: no se puede disminuir la longitud de la columna porque
--        algun valor es demasiado grande
-- CAUSA: existen valores mas largos que el nuevo limite (20).
-- CORRECCION (verificar el maximo real antes de reducir):
--   SELECT MAX(LENGTH(NOMBRE)) FROM PROVEEDORES;
--   -- y NO reducir por debajo de ese maximo (mantener VARCHAR2(150)).


-- ------------------------------------------------------------
-- CASO 4: Eliminar una columna referenciada por una clave foranea (FK activa)
-- ------------------------------------------------------------
-- SEDES.ID_SEDE es PK y esta referenciada por USUARIOS.ID_SEDE y VENTAS.ID_SEDE.
ALTER TABLE SEDES DROP COLUMN ID_SEDE;
-- ERROR ESPERADO:
--   ORA-12992: cannot drop parent key column
--   (ES) ORA-12992: no se puede eliminar la columna de clave padre
-- CAUSA: Oracle protege la integridad referencial: la columna es la clave
--        padre de FKs activas en USUARIOS y VENTAS.
-- CORRECCION (eliminar primero las FKs dependientes, si de verdad se desea;
--             en la practica NO se recomienda eliminar la PK de SEDES):
--   ALTER TABLE USUARIOS DROP CONSTRAINT <nombre_fk_usuarios_sede>;
--   ALTER TABLE VENTAS   DROP CONSTRAINT <nombre_fk_ventas_sede>;
--   -- luego recien: ALTER TABLE SEDES DROP COLUMN ID_SEDE;


-- ------------------------------------------------------------
-- CASO 5: Agregar una restriccion CHECK que los datos actuales violan
-- ------------------------------------------------------------
-- Se intenta forzar que todo PRECIO_VENTA sea >= 10, pero existen productos
-- sembrados con precios menores (p.ej. 1.50, 2.00).
ALTER TABLE PRODUCTOS ADD CONSTRAINT CK_PRECIO_MIN CHECK (PRECIO_VENTA >= 10);
-- ERROR ESPERADO:
--   ORA-02293: cannot validate (PUKIO_DB.CK_PRECIO_MIN) - check constraint violated
--   (ES) ORA-02293: no se puede validar (PUKIO_DB.CK_PRECIO_MIN) - restriccion
--        de control violada
-- CAUSA: al crear la restriccion, Oracle valida las filas existentes y varias
--        no cumplen la condicion (precios < 10).
-- CORRECCION (crear la restriccion sin validar el historico, o corregir datos):
--   ALTER TABLE PRODUCTOS ADD CONSTRAINT CK_PRECIO_MIN
--       CHECK (PRECIO_VENTA >= 10) ENABLE NOVALIDATE;
--   -- o bien ajustar/depurar previamente los datos que violan la regla.


-- ------------------------------------------------------------
-- CASO 6: Nombre de restriccion duplicado en el mismo esquema
-- ------------------------------------------------------------
-- CK_USUARIOS_ROL ya fue creada inline en 01_crear_tablas.sql.
ALTER TABLE USUARIOS ADD CONSTRAINT CK_USUARIOS_ROL
    CHECK (ROL IN ('ADMIN','CAJERO','SUPERVISOR'));
-- ERROR ESPERADO:
--   ORA-02264: name already used by an existing constraint
--   (ES) ORA-02264: nombre ya utilizado por una restriccion existente
-- CAUSA: el identificador CK_USUARIOS_ROL ya existe; los nombres de
--        restriccion deben ser unicos dentro del esquema.
-- CORRECCION (eliminar la anterior y volver a crearla ampliada):
--   ALTER TABLE USUARIOS DROP CONSTRAINT CK_USUARIOS_ROL;
--   ALTER TABLE USUARIOS ADD CONSTRAINT CK_USUARIOS_ROL
--       CHECK (ROL IN ('ADMIN','CAJERO','SUPERVISOR'));

-- ============================================================
-- FIN DE LA SIMULACION DE ERRORES ALTER TABLE
-- ============================================================
