<template>
  <div class="login-container">
    <div class="floating-shapes"></div>
    <div class="container">
      <div class="header">
        <h1>区块链房屋出租管理系统</h1>
        <p>登录或注册以访问系统</p>
      </div>
      <div class="form-container">
        <div class="tabs">
          <div class="tab active" data-tab="login">登录</div>
          <div class="tab" data-tab="register">注册</div>
        </div>

        <!-- 登录表单 -->
        <div class="form-section active" id="login">
          <div class="form-group">
            <label for="login-username">用户名/手机号</label>
            <input type="text" id="login-username" placeholder="请输入用户名或手机号">
          </div>
          <div class="form-group">
            <label for="login-password">密码</label>
            <input type="password" id="login-password" placeholder="请输入密码">
          </div>
          <div class="form-group" style="text-align: right;">
            <a href="#" style="font-size: 14px; color: #4facfe;">忘记密码？</a>
          </div>
          <button class="btn btn-primary">登录</button>
          <div v-if="errorMessage" class="error-message">{{ errorMessage }}</div>
          <div v-if="successMessage" class="success-message">{{ successMessage }}</div>
          <div class="form-footer">
            还没有账号？ <a href="#" class="switch-tab" data-target="register">立即注册</a>
          </div>
        </div>

        <!-- 注册表单 -->
        <div class="form-section" id="register">
          <div class="form-group">
            <label for="register-role">角色</label>
            <select id="register-role">
              <option value="admin">管理员</option>
              <option value="landlord">房东</option>
              <option value="tenant">租客</option>
            </select>
          </div>
          <div class="form-group">
            <label for="register-username">用户名</label>
            <input type="text" id="register-username" placeholder="请输入用户名">
          </div>
          <div class="form-group">
            <label for="register-phone">手机号</label>
            <input type="tel" id="register-phone" placeholder="请输入手机号">
          </div>
          <div class="form-group">
            <label for="register-password">密码</label>
            <input type="password" id="register-password" placeholder="请输入密码">
          </div>
          <div class="form-group">
            <label for="register-confirm-password">确认密码</label>
            <input type="password" id="register-confirm-password" placeholder="请再次输入密码">
          </div>
          <div class="form-group">
            <label for="register-security-question">安全问题</label>
            <select id="register-security-question">
              <option value="1">您的出生城市是？</option>
              <option value="2">您的小学名称是？</option>
              <option value="3">您的母亲姓名是？</option>
              <option value="4">您的第一个宠物名字是？</option>
            </select>
          </div>
          <div class="form-group">
            <label for="register-security-answer">安全问题答案</label>
            <input type="text" id="register-security-answer" placeholder="请输入安全问题答案">
          </div>
          <button class="btn btn-primary">注册</button>
          <div v-if="errorMessage" class="error-message">{{ errorMessage }}</div>
          <div v-if="successMessage" class="success-message">{{ successMessage }}</div>
          <div class="form-footer">
            已有账号？ <a href="#" class="switch-tab" data-target="login">立即登录</a>
          </div>
        </div>
        
        <!-- 找回密码模块 -->
        <div class="form-section" id="forgot-password" style="display: none;">
          <h3 style="margin-bottom: 20px; color: #333;">找回密码</h3>
          <div class="form-group">
            <label for="forgot-username">用户名/手机号</label>
            <input type="text" id="forgot-username" placeholder="请输入用户名或手机号">
          </div>
          <div class="form-group">
            <label for="forgot-security-question">安全问题</label>
            <select id="forgot-security-question">
              <option value="1">您的出生城市是？</option>
              <option value="2">您的小学名称是？</option>
              <option value="3">您的母亲姓名是？</option>
              <option value="4">您的第一个宠物名字是？</option>
            </select>
          </div>
          <div class="form-group">
            <label for="forgot-security-answer">安全问题答案</label>
            <input type="text" id="forgot-security-answer" placeholder="请输入安全问题答案">
          </div>
          <div class="form-group">
            <label for="forgot-new-password">新密码</label>
            <input type="password" id="forgot-new-password" placeholder="请输入新密码">
          </div>
          <div class="form-group">
            <label for="forgot-confirm-password">确认新密码</label>
            <input type="password" id="forgot-confirm-password" placeholder="请再次输入新密码">
          </div>
          <button class="btn btn-primary">提交</button>
          <div v-if="errorMessage" class="error-message">{{ errorMessage }}</div>
          <div v-if="successMessage" class="success-message">{{ successMessage }}</div>
          <div class="form-footer">
            <a href="#" class="back-to-login">返回登录</a>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
<script setup>
import { ref, onMounted } from 'vue';
import { useRouter } from 'vue-router';

const router = useRouter();

// 登录表单数据
const loginForm = ref({
  username: '',
  password: ''
});

// 注册表单数据
const registerForm = ref({
  role: 'tenant',
  username: '',
  phone: '',
  password: '',
  confirmPassword: '',
  securityQuestion: '1',
  securityAnswer: ''
});

// 找回密码表单数据
const forgotForm = ref({
  username: '',
  securityQuestion: '1',
  securityAnswer: '',
  newPassword: '',
  confirmPassword: ''
});

// 错误消息
const errorMessage = ref('');
const successMessage = ref('');

onMounted(() => {
  // 默认显示登录表单
  document.querySelectorAll('.form-section').forEach(section => section.style.display = 'none');
  document.getElementById('login').style.display = 'block';
  
  // 默认激活登录标签
  document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
  document.querySelector('.tab[data-tab="login"]').classList.add('active');
  
  // 设置默认标签下划线位置
  const tabs = document.querySelector('.tabs');
  tabs.style.setProperty('--tab-position', '0');
  
  // 切换标签
  document.querySelectorAll('.tab').forEach(tab => {
    tab.addEventListener('click', function () {
      const target = this.getAttribute('data-tab');

      // 切换标签状态
      document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
      this.classList.add('active');

      // 更新标签下划线位置
      const tabs = document.querySelector('.tabs');
      if (this === tabs.children[0]) {
        tabs.style.setProperty('--tab-position', '0');
      } else if (this === tabs.children[1]) {
        tabs.style.setProperty('--tab-position', '100%');
      }

      // 切换表单
      document.querySelectorAll('.form-section').forEach(section => section.style.display = 'none');
      document.getElementById(target).style.display = 'block';
      
      // 清除错误和成功消息
      errorMessage.value = '';
      successMessage.value = '';
    });
  });

  // 切换标签链接
  document.querySelectorAll('.switch-tab').forEach(link => {
    link.addEventListener('click', function (e) {
      e.preventDefault();
      const target = this.getAttribute('data-target');

      // 切换标签状态
      document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
      const activeTab = document.querySelector(`.tab[data-tab="${target}"]`);
      activeTab.classList.add('active');

      // 更新标签下划线位置
      const tabs = document.querySelector('.tabs');
      if (activeTab === tabs.children[0]) {
        tabs.style.setProperty('--tab-position', '0');
      } else if (activeTab === tabs.children[1]) {
        tabs.style.setProperty('--tab-position', '100%');
      }

      // 切换表单
      document.querySelectorAll('.form-section').forEach(section => section.style.display = 'none');
      document.getElementById(target).style.display = 'block';
      
      // 清除错误和成功消息
      errorMessage.value = '';
      successMessage.value = '';
    });
  });

  // 忘记密码链接点击事件
  document.querySelector('#login .form-group:nth-child(3) a').addEventListener('click', function (e) {
    e.preventDefault();
    
    // 隐藏所有标签
    document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
    
    // 显示找回密码模块
    document.querySelectorAll('.form-section').forEach(section => section.style.display = 'none');
    document.getElementById('forgot-password').style.display = 'block';
    
    // 清除错误和成功消息
    errorMessage.value = '';
    successMessage.value = '';
  });

  // 返回登录链接点击事件
  document.querySelector('.back-to-login').addEventListener('click', function (e) {
    e.preventDefault();
    
    // 激活登录标签
    document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
    document.querySelector('.tab[data-tab="login"]').classList.add('active');
    
    // 显示登录模块
    document.querySelectorAll('.form-section').forEach(section => section.style.display = 'none');
    document.getElementById('login').style.display = 'block';
    
    // 清除错误和成功消息
    errorMessage.value = '';
    successMessage.value = '';
  });
  
  // 登录按钮点击事件
  document.querySelector('#login .btn-primary').addEventListener('click', function () {
    handleLogin();
  });
  
  // 注册按钮点击事件
  document.querySelector('#register .btn-primary').addEventListener('click', function () {
    handleRegister();
  });
  
  // 找回密码按钮点击事件
  document.querySelector('#forgot-password .btn-primary').addEventListener('click', function () {
    handleForgotPassword();
  });
});

// 处理登录
const handleLogin = async () => {
  errorMessage.value = '';
  successMessage.value = '';
  
  // 获取表单数据
  loginForm.value.username = document.getElementById('login-username').value;
  loginForm.value.password = document.getElementById('login-password').value;
  
  // 表单验证
  if (!loginForm.value.username || !loginForm.value.password) {
    errorMessage.value = '请填写完整的登录信息';
    return;
  }
  
  try {
    const response = await fetch('http://localhost:8081/api/login', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        username: loginForm.value.username,
        password: loginForm.value.password
      })
    });
    
    const data = await response.json();
    
    if (data.code === 200) {
      successMessage.value = data.message;
      
      // 存储用户信息到localStorage
      localStorage.setItem('userInfo', JSON.stringify(data.data));
      
      // 根据角色跳转到对应页面
      setTimeout(() => {
        if (data.data.role === 'admin') {
          window.location.href = '/admin';
        } else if (data.data.role === 'landlord') {
          window.location.href = '/landlord';
        } else if (data.data.role === 'tenant') {
          window.location.href = '/tenant';
        }
      }, 1000);
    } else {
      errorMessage.value = data.message;
    }
  } catch (error) {
    errorMessage.value = '网络错误，请稍后重试';
    console.error('登录失败:', error);
  }
};

// 处理注册
const handleRegister = async () => {
  errorMessage.value = '';
  successMessage.value = '';
  
  // 获取表单数据
  registerForm.value.role = document.getElementById('register-role').value;
  registerForm.value.username = document.getElementById('register-username').value;
  registerForm.value.phone = document.getElementById('register-phone').value;
  registerForm.value.password = document.getElementById('register-password').value;
  registerForm.value.confirmPassword = document.getElementById('register-confirm-password').value;
  registerForm.value.securityQuestion = document.getElementById('register-security-question').value;
  registerForm.value.securityAnswer = document.getElementById('register-security-answer').value;
  
  // 表单验证
  if (!registerForm.value.username || !registerForm.value.phone || !registerForm.value.password || !registerForm.value.confirmPassword || !registerForm.value.securityAnswer) {
    errorMessage.value = '请填写完整的注册信息';
    return;
  }
  
  if (registerForm.value.password !== registerForm.value.confirmPassword) {
    errorMessage.value = '两次输入的密码不一致';
    return;
  }
  
  try {
    const response = await fetch('http://localhost:8081/api/register', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        username: registerForm.value.username,
        phone: registerForm.value.phone,
        password: registerForm.value.password,
        role: registerForm.value.role,
        security_question: registerForm.value.securityQuestion,
        security_answer: registerForm.value.securityAnswer
      })
    });
    
    const data = await response.json();
    
    if (data.code === 200) {
      successMessage.value = data.message;
      
      // 清空注册表单
      document.getElementById('register-username').value = '';
      document.getElementById('register-phone').value = '';
      document.getElementById('register-password').value = '';
      document.getElementById('register-confirm-password').value = '';
      document.getElementById('register-security-answer').value = '';
      
      // 跳转到登录表单
      setTimeout(() => {
        document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
        document.querySelector('.tab[data-tab="login"]').classList.add('active');
        const tabs = document.querySelector('.tabs');
        tabs.style.setProperty('--tab-position', '0');
        document.querySelectorAll('.form-section').forEach(section => section.style.display = 'none');
        document.getElementById('login').style.display = 'block';
      }, 1500);
    } else {
      errorMessage.value = data.message;
    }
  } catch (error) {
    errorMessage.value = '网络错误，请稍后重试';
    console.error('注册失败:', error);
  }
};

// 处理找回密码
const handleForgotPassword = async () => {
  errorMessage.value = '';
  successMessage.value = '';
  
  // 获取表单数据
  forgotForm.value.username = document.getElementById('forgot-username').value;
  forgotForm.value.securityQuestion = document.getElementById('forgot-security-question').value;
  forgotForm.value.securityAnswer = document.getElementById('forgot-security-answer').value;
  forgotForm.value.newPassword = document.getElementById('forgot-new-password').value;
  forgotForm.value.confirmPassword = document.getElementById('forgot-confirm-password').value;
  
  // 表单验证
  if (!forgotForm.value.username || !forgotForm.value.securityAnswer || !forgotForm.value.newPassword || !forgotForm.value.confirmPassword) {
    errorMessage.value = '请填写完整的找回密码信息';
    return;
  }
  
  if (forgotForm.value.newPassword !== forgotForm.value.confirmPassword) {
    errorMessage.value = '两次输入的密码不一致';
    return;
  }
  
  try {
    const response = await fetch('http://localhost:8081/api/forgot-password', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        username: forgotForm.value.username,
        security_question: forgotForm.value.securityQuestion,
        security_answer: forgotForm.value.securityAnswer,
        new_password: forgotForm.value.newPassword
      })
    });
    
    const data = await response.json();
    
    if (data.code === 200) {
      successMessage.value = data.message;
      
      // 清空表单
      document.getElementById('forgot-username').value = '';
      document.getElementById('forgot-security-answer').value = '';
      document.getElementById('forgot-new-password').value = '';
      document.getElementById('forgot-confirm-password').value = '';
      
      // 跳转到登录表单
      setTimeout(() => {
        document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
        document.querySelector('.tab[data-tab="login"]').classList.add('active');
        const tabs = document.querySelector('.tabs');
        tabs.style.setProperty('--tab-position', '0');
        document.querySelectorAll('.form-section').forEach(section => section.style.display = 'none');
        document.getElementById('login').style.display = 'block';
      }, 1500);
    } else {
      errorMessage.value = data.message;
    }
  } catch (error) {
    errorMessage.value = '网络错误，请稍后重试';
    console.error('找回密码失败:', error);
  }
};

</script>
<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

.login-container {
  font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
  background: linear-gradient(135deg, #f8f9fa 0%, #e9ecef 100%);
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  margin: 0;
  padding: 0;
  position: relative;
  overflow: hidden;
}

.login-container::before {
  content: '';
  position: absolute;
  top: -50%;
  left: -50%;
  width: 200%;
  height: 200%;
  background: 
    radial-gradient(circle at 20% 30%, rgba(58, 134, 255, 0.2) 0%, transparent 50%),
    radial-gradient(circle at 80% 70%, rgba(0, 180, 216, 0.15) 0%, transparent 50%),
    radial-gradient(circle at 40% 80%, rgba(58, 134, 255, 0.1) 0%, transparent 50%),
    radial-gradient(circle at 60% 20%, rgba(0, 180, 216, 0.1) 0%, transparent 50%);
  animation: pulse 8s ease-in-out infinite;
  z-index: 0;
}

.login-container::after {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: 
    url('data:image/svg+xml;utf8,<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100"><path d="M10 10L90 10L90 90L10 90Z" fill="none" stroke="rgba(58, 134, 255, 0.05)" stroke-width="0.5"/><path d="M30 10L30 90" fill="none" stroke="rgba(58, 134, 255, 0.05)" stroke-width="0.5"/><path d="M50 10L50 90" fill="none" stroke="rgba(58, 134, 255, 0.05)" stroke-width="0.5"/><path d="M70 10L70 90" fill="none" stroke="rgba(58, 134, 255, 0.05)" stroke-width="0.5"/><path d="M10 30L90 30" fill="none" stroke="rgba(58, 134, 255, 0.05)" stroke-width="0.5"/><path d="M10 50L90 50" fill="none" stroke="rgba(58, 134, 255, 0.05)" stroke-width="0.5"/><path d="M10 70L90 70" fill="none" stroke="rgba(58, 134, 255, 0.05)" stroke-width="0.5"/></svg>'),
    linear-gradient(135deg, rgba(58, 134, 255, 0.02) 0%, rgba(0, 180, 216, 0.02) 100%);
  opacity: 0.7;
  z-index: 0;
}

.login-container .floating-shapes {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  pointer-events: none;
  z-index: 0;
}

.login-container .floating-shapes::before,
.login-container .floating-shapes::after {
  content: '';
  position: absolute;
  border-radius: 50%;
  background: rgba(58, 134, 255, 0.08);
  animation: float 15s ease-in-out infinite;
}

.login-container .floating-shapes::before {
  width: 120px;
  height: 120px;
  top: 10%;
  right: 10%;
  animation-delay: 0s;
}

.login-container .floating-shapes::after {
  width: 80px;
  height: 80px;
  bottom: 15%;
  left: 15%;
  animation-delay: 5s;
}

@keyframes float {
  0%, 100% {
    transform: translateY(0) rotate(0deg);
  }
  25% {
    transform: translateY(-20px) rotate(90deg);
  }
  50% {
    transform: translateY(0) rotate(180deg);
  }
  75% {
    transform: translateY(20px) rotate(270deg);
  }
}

@keyframes pulse {
  0% {
    transform: scale(1);
    opacity: 0.6;
  }
  50% {
    transform: scale(1.1);
    opacity: 0.8;
  }
  100% {
    transform: scale(1);
    opacity: 0.6;
  }
}

.container {
  background: rgba(255, 255, 255, 0.95);
  border-radius: 20px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.15);
  overflow: hidden;
  width: 100%;
  max-width: 480px;
  backdrop-filter: blur(10px);
  border: 1px solid rgba(255, 255, 255, 0.2);
  position: relative;
  z-index: 1;
  transition: all 0.3s ease;
}

.container:hover {
  box-shadow: 0 25px 70px rgba(0, 0, 0, 0.2);
  transform: translateY(-5px);
}

.header {
  background: linear-gradient(135deg, #3a86ff 0%, #00b4d8 100%);
  color: white;
  padding: 40px 30px;
  text-align: center;
  position: relative;
  overflow: hidden;
}

.header::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: url('data:image/svg+xml;utf8,<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><circle cx="25" cy="25" r="2" fill="rgba(255,255,255,0.3)"/><circle cx="75" cy="75" r="2" fill="rgba(255,255,255,0.3)"/><circle cx="75" cy="25" r="2" fill="rgba(255,255,255,0.3)"/><circle cx="25" cy="75" r="2" fill="rgba(255,255,255,0.3)"/></svg>');
  opacity: 0.3;
}

.header h1 {
  font-size: 28px;
  font-weight: 700;
  margin-bottom: 12px;
  position: relative;
  z-index: 1;
  letter-spacing: -0.5px;
}

.header p {
  font-size: 16px;
  opacity: 0.95;
  position: relative;
  z-index: 1;
  font-weight: 400;
}

.form-container {
  padding: 40px 30px;
}

.tabs {
  display: flex;
  margin-bottom: 30px;
  border-bottom: 1px solid #e9ecef;
  position: relative;
  --tab-position: 0;
}

.tabs::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 0;
  width: 50%;
  height: 2px;
  background: linear-gradient(135deg, #3a86ff 0%, #00b4d8 100%);
  transition: all 0.3s ease;
  transform: translateX(var(--tab-position, 0));
}

.tab {
  flex: 1;
  text-align: center;
  padding: 15px 0;
  cursor: pointer;
  font-size: 16px;
  font-weight: 600;
  color: #6c757d;
  border-bottom: 2px solid transparent;
  transition: all 0.3s ease;
  position: relative;
  z-index: 1;
}

.tab:hover {
  color: #3a86ff;
}

.tab.active {
  color: #3a86ff;
  border-bottom-color: transparent;
}

.form-group {
  margin-bottom: 24px;
  position: relative;
}

.form-group label {
  display: block;
  margin-bottom: 10px;
  font-size: 14px;
  font-weight: 600;
  color: #495057;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  font-size: 13px;
}

.form-group select,
.form-group input {
  width: 100%;
  padding: 14px 20px;
  border: 1px solid #dee2e6;
  border-radius: 10px;
  font-size: 15px;
  transition: all 0.3s ease;
  background: rgba(255, 255, 255, 0.9);
  box-shadow: inset 0 1px 3px rgba(0, 0, 0, 0.05);
}

.form-group select:focus,
.form-group input:focus {
  outline: none;
  border-color: #3a86ff;
  box-shadow: 0 0 0 3px rgba(58, 134, 255, 0.1);
  transform: translateY(-1px);
}

.form-group select {
  appearance: none;
  background-image: url('data:image/svg+xml;utf8,<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="%236c757d" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="6 9 12 15 18 9"></polyline></svg>');
  background-repeat: no-repeat;
  background-position: right 15px center;
  padding-right: 40px;
}

.btn {
  width: 100%;
  padding: 16px;
  border: none;
  border-radius: 12px;
  font-size: 16px;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.3s ease;
  position: relative;
  overflow: hidden;
  text-transform: uppercase;
  letter-spacing: 1px;
}

.btn-primary {
  background: linear-gradient(135deg, #3a86ff 0%, #00b4d8 100%);
  color: white;
  box-shadow: 0 4px 15px rgba(58, 134, 255, 0.3);
}

.btn-primary:hover {
  transform: translateY(-3px);
  box-shadow: 0 8px 20px rgba(58, 134, 255, 0.4);
}

.btn-primary:active {
  transform: translateY(0);
  box-shadow: 0 4px 10px rgba(58, 134, 255, 0.3);
}

.btn::before {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.2), transparent);
  transition: left 0.6s ease;
}

.btn:hover::before {
  left: 100%;
}

.form-footer {
  margin-top: 24px;
  text-align: center;
  font-size: 14px;
  color: #6c757d;
}

.form-footer a {
  color: #3a86ff;
  text-decoration: none;
  font-weight: 600;
  transition: all 0.3s ease;
  position: relative;
}

.form-footer a:hover {
  color: #00b4d8;
  text-decoration: none;
}

.form-footer a::after {
  content: '';
  position: absolute;
  bottom: -2px;
  left: 0;
  width: 0;
  height: 2px;
  background: linear-gradient(135deg, #3a86ff 0%, #00b4d8 100%);
  transition: width 0.3s ease;
}

.form-footer a:hover::after {
  width: 100%;
}

.form-section {
  display: none;
}

#forgot-password h3 {
  margin-bottom: 24px;
  color: #343a40;
  font-size: 20px;
  font-weight: 700;
  text-align: center;
  letter-spacing: -0.5px;
}

.error-message {
  color: #dc3545;
  font-size: 13px;
  margin-top: 8px;
  font-weight: 500;
}

.success-message {
  color: #28a745;
  font-size: 13px;
  margin-top: 8px;
  font-weight: 500;
}

/* 响应式设计 */
@media (max-width: 480px) {
  .container {
    margin: 0 20px;
    border-radius: 16px;
  }
  
  .header {
    padding: 30px 20px;
  }
  
  .header h1 {
    font-size: 24px;
  }
  
  .form-container {
    padding: 30px 20px;
  }
  
  .form-group select,
  .form-group input {
    padding: 12px 16px;
  }
  
  .btn {
    padding: 14px;
  }
}
</style>