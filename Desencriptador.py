import http.server
import socketserver
import json
import random
from mpmath import mp

ALFABETO = list("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnñopqrstuvwxyzáéíóúÁÉÍÓÚüÜ¿¡0123456789 ,.!?\n")
PORT = 8080

# ---------- FUNCIONES DE DESCIFRADO ----------
def obtener_decimales_pi(n=100):
    mp.dps = n + 1
    return str(mp.pi)[2:]

def generar_alfabeto_dinamico(clave):
    random.seed(clave)
    alfabeto = ALFABETO.copy()
    random.shuffle(alfabeto)
    return alfabeto

def mensaje_a_valores(mensaje, alfabeto_dinamico):
    return [alfabeto_dinamico.index(letra) for letra in mensaje if letra in alfabeto_dinamico]

def valores_a_mensaje(valores, alfabeto_dinamico):
    return ''.join([alfabeto_dinamico[v] for v in valores])

def descifrar_valores(valores, clave, longitud_alfabeto):
    clave_numerica = [int(c) for c in clave]
    return [(valor - clave_numerica[i % len(clave_numerica)] - i) % longitud_alfabeto for i, valor in enumerate(valores)]

def eliminar_ruido_ascii(mensaje_con_ruido, pi_decimales):
    if mensaje_con_ruido.startswith("PI:"):
        mensaje_con_ruido = mensaje_con_ruido[3:]
    resultado, i, pi_index = [], 0, 0
    while i < len(mensaje_con_ruido) and pi_index < len(pi_decimales):
        salto = int(pi_decimales[pi_index])
        pi_index += 1
        for _ in range(salto):
            if i < len(mensaje_con_ruido):
                resultado.append(mensaje_con_ruido[i])
                i += 1
        if i < len(mensaje_con_ruido):
            i += 1  # saltar el ruido
    return ''.join(resultado)

def descifrar_mensaje(mensaje_cifrado, clave):
    alfabeto_dinamico = generar_alfabeto_dinamico(clave)
    pi_decimales = obtener_decimales_pi(len(mensaje_cifrado))
    mensaje_limpio = eliminar_ruido_ascii(mensaje_cifrado, pi_decimales)
    valores = mensaje_a_valores(mensaje_limpio, alfabeto_dinamico)
    valores_descifrados = descifrar_valores(valores, clave, len(alfabeto_dinamico))
    return valores_a_mensaje(valores_descifrados, alfabeto_dinamico)

# ---------- SERVIDOR HTTP ----------
class MyHandler(http.server.SimpleHTTPRequestHandler):
    def do_POST(self):
        if self.path != '/descifrar':
            self.send_error(404, "Ruta no encontrada")
            return

        content_length = int(self.headers['Content-Length'])
        post_data = self.rfile.read(content_length)
        data = json.loads(post_data.decode('utf-8'))

        mensaje_cifrado = data.get("mensaje", "")
        clave = data.get("clave", "")

        mensaje_descifrado = descifrar_mensaje(mensaje_cifrado, clave)

        with open("mensaje_cifrado.txt", "w", encoding="utf-8") as f:
            f.write(mensaje_cifrado)

        with open("mensaje_descifrado.txt", "w", encoding="utf-8") as f:
            f.write(mensaje_descifrado)

        self.send_response(200)
        self.end_headers()

if __name__ == "__main__":
    with socketserver.TCPServer(("", PORT), MyHandler) as httpd:
        print(f"🟢 Servidor escuchando en http://localhost:{PORT}/descifrar")
        httpd.serve_forever()