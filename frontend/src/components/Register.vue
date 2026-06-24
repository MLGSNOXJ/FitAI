<template>
  <div class="auth-wrapper">
    <form @submit.prevent="handleSubmit" class="auth-form">
      <h2 class="form-title">Регистрация</h2>
      <p class="form-subtitle">Создайте аккаунт в FitAI</p>

      <!-- Блоки для ошибок и успехов -->
      <div v-if="error" class="alert alert-error">{{ error }}</div>
      <div v-if="success" class="alert alert-success">{{ success }}</div>

      <!-- Поля ввода -->
      <div class="form-group">
        <label for="email">Email</label>
        <input 
          type="email" 
          id="email" 
          v-model="form.email" 
          required 
          placeholder="example@mail.com" 
          :disabled="loading"
        />
      </div>

      <div class="form-group">
        <label for="username">Имя пользователя</label>
        <input 
          type="text" 
          id="username" 
          v-model="form.username" 
          required 
          placeholder="Ваш никнейм" 
          :disabled="loading"
        />
      </div>

      <div class="form-group">
        <label for="password">Пароль</label>
        <input 
          type="password" 
          id="password" 
          v-model="form.password" 
          required 
          placeholder="Минимум 6 символов" 
          :disabled="loading"
        />
      </div>

      <!-- Кнопка отправки -->
      <button type="submit" class="btn-submit" :disabled="loading">
        <span v-if="!loading">Зарегистрироваться</span>
        <span v-else>Загрузка...</span>
      </button>
      
      <p class="login-link">
        Уже есть аккаунт? <a href="/login">Войти</a>
      </p>
    </form>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue';

// Состояние формы
const form = reactive({
  email: '',
  username: '',
  password: ''
});

// Состояние UI
const loading = ref(false);
const error = ref('');
const success = ref('');

// ⚠️ ВАЖНО: Укажите порт, который задан в вашем .env файле (SERVER_PORT)
const API_URL = 'http://localhost:8080/api/auth/register';

const handleSubmit = async () => {
  loading.value = true;
  error.value = '';
  success.value = '';

  try {
    const response = await fetch(API_URL, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        email: form.email,
        username: form.username,
        password: form.password,
      }),
    });

    const data = await response.json();

    // Если бэкенд вернул ошибку (400 или 409)
    if (!response.ok) {
      throw new Error(data.error || 'Произошла ошибка на сервере');
    }

    // Успешная регистрация
    success.value = `Добро пожаловать, ${data.user.username}!`;
    console.log('Токен и данные пользователя:', data);
    
    // Здесь можно сохранить токен:
    // localStorage.setItem('token', data.token);
    // window.location.href = '/dashboard';

    // Очистка формы
    form.email = '';
    form.username = '';
    form.password = '';

  } catch (err) {
    // Обработка ошибок (включая сетевые)
    if (err.message.includes('Failed to fetch')) {
      error.value = 'Нет связи с сервером. Проверьте, запущен ли бэкенд.';
    } else {
      error.value = err.message;
    }
  } finally {
    loading.value = false;
  }
};
</script>

<style scoped>
.auth-wrapper {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
  background-color: #f3f4f6;
  font-family: 'Inter', system-ui, -apple-system, sans-serif;
  padding: 20px;
}

.auth-form {
  background: #ffffff;
  padding: 40px;
  border-radius: 12px;
  box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.1), 0 8px 10px -6px rgba(0, 0, 0, 0.1);
  width: 100%;
  max-width: 420px;
}

.form-title {
  margin: 0 0 8px 0;
  font-size: 28px;
  font-weight: 700;
  color: #111827;
  text-align: center;
}

.form-subtitle {
  margin: 0 0 24px 0;
  font-size: 14px;
  color: #6b7280;
  text-align: center;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 6px;
  font-size: 14px;
  font-weight: 500;
  color: #374151;
}

.form-group input {
  width: 100%;
  padding: 10px 14px;
  font-size: 15px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  outline: none;
  transition: border-color 0.2s, box-shadow 0.2s;
  box-sizing: border-box;
}

.form-group input:focus {
  border-color: #3b82f6;
  box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.2);
}

.btn-submit {
  width: 100%;
  padding: 12px;
  font-size: 16px;
  font-weight: 600;
  color: #ffffff;
  background-color: #3b82f6;
  border: none;
  border-radius: 8px;
  cursor: pointer;
  transition: background-color 0.2s;
  margin-top: 10px;
}

.btn-submit:hover:not(:disabled) {
  background-color: #2563eb;
}

.btn-submit:disabled {
  background-color: #93c5fd;
  cursor: not-allowed;
}

.alert {
  padding: 12px;
  border-radius: 8px;
  margin-bottom: 20px;
  font-size: 14px;
  text-align: center;
}

.alert-error {
  background-color: #fee2e2;
  color: #991b1b;
  border: 1px solid #fecaca;
}

.alert-success {
  background-color: #dcfce7;
  color: #166534;
  border: 1px solid #bbf7d0;
}

.login-link {
  margin-top: 24px;
  text-align: center;
  font-size: 14px;
  color: #6b7280;
}

.login-link a {
  color: #3b82f6;
  text-decoration: none;
  font-weight: 500;
}

.login-link a:hover {
  text-decoration: underline;
}
</style>