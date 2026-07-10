-- ============================================================
-- PUKIO - Sistema POS
-- Script 05: Automatizacion de Reportes Nocturnos (Job 02:00 a.m.)
-- Base de Datos: Oracle 21c XE
-- ============================================================
-- OBJETIVO (correccion del profesor):
--   Generar de forma AUTOMATICA, cada noche a las 02:00 a.m., un
--   resumen consolidado del dia por SEDE:
--     - Dinero total recaudado por ventas (ingresos, IGV, ticket promedio)
--     - Gastos del dia (costo de mercaderia vendida = PRECIO_COMPRA * CANTIDAD)
--     - Balance del dia (ingresos - gastos)
--     - Alerta de stock (# de productos en o por debajo del stock minimo)
--
--   Se implementa con:
--     1) Tabla PUKIO_DWH.RPT_RESUMEN_DIARIO (reportes precalculados)
--     2) Procedimiento PUKIO_DWH.SP_GENERAR_RESUMEN_DIARIO
--     3) Job DBMS_SCHEDULER PUKIO_DWH.JOB_RESUMEN_DIARIO (FREQ=DAILY BYHOUR=2)
-- ============================================================

ALTER SESSION SET CURRENT_SCHEMA = PUKIO_DWH;

-- ------------------------------------------------------------
-- 1. TABLA DE REPORTES PRECALCULADOS (una fila por sede y dia)
-- ------------------------------------------------------------
CREATE TABLE RPT_RESUMEN_DIARIO (
    ID_RESUMEN           NUMBER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    FECHA_REPORTE        DATE            NOT NULL,
    ID_SEDE              NUMBER,
    NOMBRE_SEDE          VARCHAR2(120)   DEFAULT 'SIN SEDE' NOT NULL,
    TOTAL_VENTAS         NUMBER(10)      DEFAULT 0,
    TOTAL_UNIDADES       NUMBER(12)      DEFAULT 0,
    TOTAL_INGRESOS       NUMBER(14,2)    DEFAULT 0,   -- dinero total recaudado (TOTAL de ventas)
    TOTAL_IGV            NUMBER(14,2)    DEFAULT 0,
    TOTAL_GASTOS         NUMBER(14,2)    DEFAULT 0,   -- costo de mercaderia vendida (gastos)
    BALANCE_DIA          NUMBER(14,2)    DEFAULT 0,   -- ingresos - gastos
    TICKET_PROMEDIO      NUMBER(12,2)    DEFAULT 0,
    PRODUCTOS_BAJO_STOCK NUMBER(10)      DEFAULT 0,   -- alerta de stock
    GENERADO_EN          TIMESTAMP       DEFAULT SYSTIMESTAMP,
    CONSTRAINT UQ_RPT_FECHA_SEDE UNIQUE (FECHA_REPORTE, ID_SEDE)
);

COMMENT ON TABLE RPT_RESUMEN_DIARIO IS
    'Reportes precalculados por sede/dia, poblados por el job nocturno JOB_RESUMEN_DIARIO a las 02:00 a.m.';

-- ------------------------------------------------------------
-- 2. PROCEDIMIENTO DE CARGA DEL RESUMEN DEL DIA ANTERIOR
-- ------------------------------------------------------------
CREATE OR REPLACE PROCEDURE SP_GENERAR_RESUMEN_DIARIO (
    p_fecha IN DATE DEFAULT NULL
) AS
    -- Por defecto consolida el dia anterior (el job corre a las 02:00 a.m.)
    v_fecha DATE := NVL(TRUNC(p_fecha), TRUNC(SYSDATE) - 1);
    v_bajo_stock NUMBER;
BEGIN
    -- Recalculo idempotente: limpiar el resumen previo de esa fecha
    DELETE FROM RPT_RESUMEN_DIARIO WHERE FECHA_REPORTE = v_fecha;

    -- Alerta de stock es global (catalogo compartido). Se calcula una vez.
    SELECT COUNT(*) INTO v_bajo_stock
    FROM PUKIO_DB.PRODUCTOS
    WHERE ACTIVO = 1 AND STOCK <= STOCK_MINIMO;

    -- Consolidado por SEDE del dia. Se calculan por separado dos niveles de
    -- agregacion para EVITAR el doble conteo del total de cabecera al unir
    -- VENTAS con DETALLE_VENTA (una venta con N lineas apareceria N veces):
    --   CAB = agregados de CABECERA (dinero recaudado, IGV, # ventas)  -> desde VENTAS
    --   DET = agregados de DETALLE  (unidades y gastos = costo vendido) -> desde DETALLE_VENTA
    --   INGRESOS = SUM(TOTAL) de ventas (dinero recaudado)
    --   GASTOS   = SUM(PRECIO_COMPRA * CANTIDAD) (costo de lo vendido)
    --   BALANCE  = INGRESOS - GASTOS
    INSERT INTO RPT_RESUMEN_DIARIO (
        FECHA_REPORTE, ID_SEDE, NOMBRE_SEDE, TOTAL_VENTAS, TOTAL_UNIDADES,
        TOTAL_INGRESOS, TOTAL_IGV, TOTAL_GASTOS, BALANCE_DIA,
        TICKET_PROMEDIO, PRODUCTOS_BAJO_STOCK
    )
    SELECT
        v_fecha,
        CAB.ID_SEDE,
        NVL(S.NOMBRE, 'SIN SEDE'),
        CAB.NUM_VENTAS,
        NVL(DET.TOTAL_UNIDADES, 0),
        CAB.TOTAL_INGRESOS,
        CAB.TOTAL_IGV,
        NVL(DET.TOTAL_GASTOS, 0),
        CAB.TOTAL_INGRESOS - NVL(DET.TOTAL_GASTOS, 0),
        ROUND(CAB.TOTAL_INGRESOS / NULLIF(CAB.NUM_VENTAS, 0), 2),
        v_bajo_stock
    FROM (
        -- Nivel CABECERA: una fila por sede, sin duplicar el TOTAL de la venta
        SELECT
            V.ID_SEDE,
            COUNT(*)          AS NUM_VENTAS,
            SUM(V.TOTAL)      AS TOTAL_INGRESOS,
            SUM(V.IGV)        AS TOTAL_IGV
        FROM PUKIO_DB.VENTAS V
        WHERE TRUNC(V.FECHA_VENTA) = v_fecha
          AND V.ESTADO = 'COMPLETADA'
        GROUP BY V.ID_SEDE
    ) CAB
    LEFT JOIN (
        -- Nivel DETALLE: unidades vendidas y costo de mercaderia por sede
        SELECT
            V.ID_SEDE,
            SUM(DV.CANTIDAD)                    AS TOTAL_UNIDADES,
            SUM(DV.CANTIDAD * P.PRECIO_COMPRA)  AS TOTAL_GASTOS
        FROM PUKIO_DB.VENTAS V
        INNER JOIN PUKIO_DB.DETALLE_VENTA DV ON DV.ID_VENTA   = V.ID_VENTA
        INNER JOIN PUKIO_DB.PRODUCTOS P      ON P.ID_PRODUCTO = DV.ID_PRODUCTO
        WHERE TRUNC(V.FECHA_VENTA) = v_fecha
          AND V.ESTADO = 'COMPLETADA'
        GROUP BY V.ID_SEDE
    ) DET ON DET.ID_SEDE = CAB.ID_SEDE
    LEFT JOIN PUKIO_DB.SEDES S ON S.ID_SEDE = CAB.ID_SEDE;

    COMMIT;
EXCEPTION
    WHEN OTHERS THEN
        ROLLBACK;
        RAISE_APPLICATION_ERROR(-20010, 'Error generando resumen diario: ' || SQLERRM);
END;
/

-- ------------------------------------------------------------
-- 3. JOB NOCTURNO (DBMS_SCHEDULER) A LAS 02:00 A.M. TODOS LOS DIAS
-- ------------------------------------------------------------
-- Se elimina primero si ya existe, para que el script sea re-ejecutable.
BEGIN
    BEGIN
        DBMS_SCHEDULER.DROP_JOB(job_name => 'JOB_RESUMEN_DIARIO', force => TRUE);
    EXCEPTION
        WHEN OTHERS THEN NULL; -- si no existe, continuar
    END;

    DBMS_SCHEDULER.CREATE_JOB (
        job_name        => 'JOB_RESUMEN_DIARIO',
        job_type        => 'STORED_PROCEDURE',
        job_action      => 'PUKIO_DWH.SP_GENERAR_RESUMEN_DIARIO',
        start_date      => TRUNC(SYSDATE) + 1 + 2/24,   -- manana a las 02:00 a.m.
        repeat_interval => 'FREQ=DAILY; BYHOUR=2; BYMINUTE=0; BYSECOND=0',
        enabled         => TRUE,
        comments        => 'Genera el resumen diario de ventas por sede para reportes ejecutivos.'
    );
END;
/

-- ------------------------------------------------------------
-- 4. EJECUCION MANUAL DE PRUEBA (opcional)
--    Permite verificar el reporte sin esperar a las 2:00 a.m.
--    Descomentar para poblar el resumen de HOY manualmente:
-- ------------------------------------------------------------
-- BEGIN
--     PUKIO_DWH.SP_GENERAR_RESUMEN_DIARIO(TRUNC(SYSDATE));
-- END;
-- /
-- SELECT * FROM PUKIO_DWH.RPT_RESUMEN_DIARIO ORDER BY FECHA_REPORTE DESC, NOMBRE_SEDE;

COMMIT;
