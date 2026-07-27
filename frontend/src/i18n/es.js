export default {
  app: { tagline: 'Lectura en Inglés', footer: 'Sin cuenta · Sin datos guardados · Sin estado' },
  step: { level: '¿Cuál es tu nivel?', topic: '¿Qué quieres leer?' },
  sub: { level: 'Elige tu nivel CEFR para adaptar el texto a tus habilidades.', topic: 'Elige un tema o escribe algo que te interese.' },
  level: {
    'A1-A2': 'Principiante', B1: 'Intermedio', 'B1-B2': 'Intermedio Alto',
    C1: 'Avanzado', 'C1-C2': 'Competente', C2: 'Maestría',
  },
  topic: {
    placeholder: 'O escribe tu propio tema...',
    chips: ['Tecnología', 'Ciencia', 'Naturaleza', 'Deportes', 'Viajes', 'Salud', 'Negocios', 'Cultura'],
    news: 'Usar noticias actuales',
    length: 'Extensión', short: 'Corta', long: 'Larga',
    generate: 'Generar', back: 'Atrás',
  },
  reading: {
    loading: 'Generando tu texto...',
    tryAgain: 'Reintentar', change: 'Cambiar opciones', newText: 'Nuevo texto',
    verified: 'Verificado', unverified: 'No verificado',
    source: 'Fuente:', newsOffline: 'Noticias no disponibles — texto genérico',
    translate: 'Traducir', explanation: 'Explicación', translation: 'Traducción',
    error: {
      rate_limited: 'Demasiadas solicitudes. Espera un momento y vuelve a intentarlo.',
      generation_failed: 'El servicio no está disponible. Inténtalo de nuevo más tarde.',
      default: 'Algo salió mal. Inténtalo de nuevo.',
    },
  },
}
