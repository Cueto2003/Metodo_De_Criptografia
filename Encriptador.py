# ----------- cliente.py -----------
import random
from mpmath import mp
import json
import urllib.request

ALFABETO = list("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmn\u00f1opqrstuvwxyz\u00e1\u00e9\u00ed\u00f3\u00fa\u00c1\u00c9\u00cd\u00d3\u00da\u00fc\u00dc\u00bf\u00a10123456789 ,.!?\n")

def obtener_decimales_pi(n=100):
    mp.dps = n + 1
    return str(mp.pi)[2:]

def generar_alfabeto_dinamico(clave):
    random.seed(clave)
    alfabeto = ALFABETO.copy()
    random.shuffle(alfabeto)
    return alfabeto

def mensaje_a_valores(mensaje, alfabeto_dinamico):
    return [alfabeto_dinamico.index(letra) for letra in mensaje]

def valores_a_mensaje(valores, alfabeto_dinamico):
    return ''.join([alfabeto_dinamico[v] for v in valores])

def cifrar_valores(valores, clave, longitud_alfabeto):
    clave_numerica = [int(c) for c in clave]
    return [(valor + clave_numerica[i % len(clave_numerica)] + i) % longitud_alfabeto for i, valor in enumerate(valores)]

def insertar_ruido_ascii(mensaje_cifrado, pi_decimales):
    resultado, i, pi_index = [], 0, 0
    while i < len(mensaje_cifrado) and pi_index < len(pi_decimales):
        salto = int(pi_decimales[pi_index])
        pi_index += 1
        for _ in range(salto):
            if i < len(mensaje_cifrado):
                resultado.append(mensaje_cifrado[i])
                i += 1
        if i < len(mensaje_cifrado):
            resultado.append(chr(random.randint(35, 170)))
    return "PI:" + ''.join(resultado)

def cifrar_mensaje(mensaje, clave):
    alfabeto_dinamico = generar_alfabeto_dinamico(clave)
    valores = mensaje_a_valores(mensaje, alfabeto_dinamico)
    valores_cifrados = cifrar_valores(valores, clave, len(alfabeto_dinamico))
    mensaje_cifrado = valores_a_mensaje(valores_cifrados, alfabeto_dinamico)
    pi_decimales = obtener_decimales_pi(len(mensaje_cifrado))
    return insertar_ruido_ascii(mensaje_cifrado, pi_decimales)

def enviar_mensaje_al_servidor(mensaje, clave):
    datos = json.dumps({"mensaje": mensaje, "clave": clave}).encode('utf-8')
    req = urllib.request.Request("http://localhost:8080/descifrar", data=datos, headers={'Content-Type': 'application/json'})
    with urllib.request.urlopen(req) as response:
        print("🔓 Respuesta del servidor:")
        print(response.read().decode())

if __name__ == "__main__":
    with open("./mensaje.txt", "r", encoding="utf-8") as f:
        mensaje = f.read().strip()

    with open("./clave.txt", "r", encoding="utf-8") as f:
        clave = f.read().strip()

    mensaje_cifrado = cifrar_mensaje(mensaje, clave)
    print("🔐 Mensaje cifrado listo para enviar:")
    print(mensaje_cifrado)
    enviar_mensaje_al_servidor(mensaje_cifrado, clave)
