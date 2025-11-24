# 🔐 Sistema de Cifrado y Descifrado con Microservicios (Python)

Este proyecto consiste en dos scripts que funcionan como microservicios: uno para **cifrar** mensajes y otro para **descifrarlos**, usando una técnica personalizada basada en un alfabeto dinámico, una clave numérica, y los decimales del número π (pi) para insertar ruido.

---

## 📁 Archivos

- `Encriptador.py` → Cliente que cifra el mensaje y lo envía al servidor.  
- `Desencriptador.py` → Servidor que escucha peticiones HTTP y descifra los mensajes recibidos.

---

## 🚀 Cómo funciona

### 1. 🧪 Cifrado (`Encriptador.py`)

1. **Lee** dos archivos:
   - `mensaje.txt` → contiene el mensaje plano.
   - `clave.txt` → contiene la clave numérica (por ejemplo: `"123456"`).

2. **Genera** un alfabeto dinámico mezclando los caracteres válidos, basado en la clave.

3. **Convierte** el mensaje en una lista de números según su posición en el alfabeto dinámico.

4. **Aplica** un desplazamiento dinámico a cada número usando:
   - Los dígitos de la clave.
   - La posición del carácter en el mensaje.

5. **Reconstruye** el mensaje cifrado.

6. **Inserta ruido** (caracteres ASCII aleatorios) en posiciones determinadas por los decimales de π (pi).

7. **Envía** el mensaje cifrado al servidor mediante una petición HTTP `POST`.

---

### 2. 🧩 Descifrado (`Desencriptador.py`)

1. **Escucha** peticiones `POST` en `http://localhost:8080/descifrar`.

2. Cuando recibe un mensaje:
   - Extrae y elimina los caracteres de ruido según el patrón de pi.
   - Reconstruye el alfabeto dinámico con la clave recibida.
   - Convierte el mensaje cifrado en valores numéricos.
   - Aplica el proceso inverso para recuperar el mensaje original.

3. **Guarda**:
   - El mensaje cifrado en `mensaje_cifrado.txt`
   - El mensaje descifrado en `mensaje_descifrado.txt`

---

## ▶️ Cómo ejecutar

### 1. Ejecutar el servidor (en una terminal):

```bash
python3 Desencriptador.py
