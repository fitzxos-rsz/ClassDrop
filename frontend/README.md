# Frontend - Plataforma Web

Interfaz responsive construida con **Vue 3 + Vuetify** y gestionada con **yarn**.

```bash
cd frontend
yarn install
yarn dev
```

Vite publica la interfaz en `http://localhost:5173` y redirige `/api` al backend
en `http://localhost:8080`. La sesión se gestiona mediante cookies HttpOnly y las
solicitudes que cambian datos envían el token CSRF recibido al iniciar sesión.

Para generar los estáticos: `yarn build`.
