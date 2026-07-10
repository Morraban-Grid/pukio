-- ============================================================
-- PUKIO - Sistema POS
-- Script 99: Limpieza total (Drop Tables, Sequences, Jobs)
-- Base de Datos: Oracle 21c XE
-- IMPORTANTE: Ejecutar este script en la misma cuenta o cambiar el
--             esquema al cual pertenecen los objetos a eliminar.
-- ============================================================

-- ------------------------------------------------------------
-- 1. LIMPIEZA DEL ESQUEMA ANALITICO (PUKIO_DWH)
-- ------------------------------------------------------------
ALTER SESSION SET CURRENT_SCHEMA = PUKIO_DWH;

-- Eliminar el job nocturno si existe
BEGIN
    DBMS_SCHEDULER.DROP_JOB(job_name => 'JOB_RESUMEN_DIARIO', force => TRUE);
EXCEPTION
    WHEN OTHERS THEN NULL;
END;
/

-- Eliminar procedimientos, vista y tablas del DWH
BEGIN EXECUTE IMMEDIATE 'DROP PROCEDURE SP_GENERAR_RESUMEN_DIARIO'; EXCEPTION WHEN OTHERS THEN NULL; END;
/
BEGIN EXECUTE IMMEDIATE 'DROP VIEW VW_VENTAS_DETALLADA';           EXCEPTION WHEN OTHERS THEN NULL; END;
/
BEGIN EXECUTE IMMEDIATE 'DROP TABLE RPT_RESUMEN_DIARIO CASCADE CONSTRAINTS'; EXCEPTION WHEN OTHERS THEN NULL; END;
/
BEGIN EXECUTE IMMEDIATE 'DROP TABLE CROSSTAB_VENTAS   CASCADE CONSTRAINTS'; EXCEPTION WHEN OTHERS THEN NULL; END;
/
BEGIN EXECUTE IMMEDIATE 'DROP TABLE DWH_VENTAS        CASCADE CONSTRAINTS'; EXCEPTION WHEN OTHERS THEN NULL; END;
/

-- ------------------------------------------------------------
-- 2. LIMPIEZA DEL ESQUEMA TRANSACCIONAL (PUKIO_DB)
-- ------------------------------------------------------------
ALTER SESSION SET CURRENT_SCHEMA = PUKIO_DB;

-- Eliminar tablas con llaves foraneas usando CASCADE CONSTRAINTS
-- (orden hijo -> padre; SEDES se elimina al final por ser referenciada)
DROP TABLE DETALLE_VENTA CASCADE CONSTRAINTS;
DROP TABLE VENTAS        CASCADE CONSTRAINTS;
DROP TABLE CLIENTES      CASCADE CONSTRAINTS;
DROP TABLE PRODUCTOS     CASCADE CONSTRAINTS;
DROP TABLE PROVEEDORES   CASCADE CONSTRAINTS;
DROP TABLE CATEGORIAS    CASCADE CONSTRAINTS;
DROP TABLE USUARIOS      CASCADE CONSTRAINTS;
DROP TABLE SEDES         CASCADE CONSTRAINTS;

-- Eliminar secuencia
DROP SEQUENCE SEQ_COMPROBANTE;

COMMIT;
