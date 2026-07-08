"""
Test E2E (Selenium) - Login de Pukio POS
=============================================================
Que hace:
    1. Abre el navegador Chrome.
    2. Va a http://localhost:8000/frontend/index.html
    3. Llena el formulario de login con admin / admin123.
    4. Hace clic en "Iniciar Sesion".
    5. Verifica que la pagina redirige a dashboard.html y que
       aparece el elemento <span id="welcome-username"> propio
       del Dashboard (solo visible tras un login exitoso).

Requisitos previos (ver instrucciones detalladas mas abajo en el chat):
    - Backend corriendo en Tomcat (http://localhost:8080/backend/api)
    - Frontend servido en http://localhost:8000 (python -m http.server 8000)
    - Google Chrome instalado
    - Libreria "selenium" instalada (pip install -r requirements.txt)

Como ejecutarlo:
    python test_login_selenium.py
=============================================================
"""

from selenium import webdriver
from selenium.webdriver.common.by import By
from selenium.webdriver.support.ui import WebDriverWait
from selenium.webdriver.support import expected_conditions as EC

# ---- Configuracion ----
URL_LOGIN = "http://localhost:8000/frontend/index.html"
USUARIO = "admin"
PASSWORD = "admin123"
TIMEOUT_SEGUNDOS = 10


def test_login_exitoso_redirige_a_dashboard():
    driver = webdriver.Chrome()
    try:
        driver.maximize_window()
        driver.get(URL_LOGIN)

        # 1. Esperar a que el formulario de login este presente
        campo_usuario = WebDriverWait(driver, TIMEOUT_SEGUNDOS).until(
            EC.presence_of_element_located((By.ID, "username"))
        )
        campo_password = driver.find_element(By.ID, "password")

        # 2. Llenar credenciales
        campo_usuario.clear()
        campo_usuario.send_keys(USUARIO)
        campo_password.clear()
        campo_password.send_keys(PASSWORD)

        # 3. Enviar el formulario
        formulario = driver.find_element(By.ID, "login-form")
        formulario.submit()

        # 4. Esperar la redireccion a dashboard.html
        WebDriverWait(driver, TIMEOUT_SEGUNDOS).until(
            EC.url_contains("dashboard.html")
        )
        assert "dashboard.html" in driver.current_url, (
            f"Se esperaba redireccion a dashboard.html, pero la URL actual es: "
            f"{driver.current_url}"
        )

        # 5. Verificar que aparece el elemento propio del Dashboard
        elemento_bienvenida = WebDriverWait(driver, TIMEOUT_SEGUNDOS).until(
            EC.presence_of_element_located((By.ID, "welcome-username"))
        )
        assert elemento_bienvenida.is_displayed(), (
            "El elemento #welcome-username deberia estar visible en el Dashboard"
        )

        print("[OK] Login exitoso: se redirigio al Dashboard y se encontro #welcome-username")

    finally:
        driver.quit()


if __name__ == "__main__":
    test_login_exitoso_redirige_a_dashboard()
