/**
 * Babylon.js 备选加载方案
 * 如果CDN加载失败，提供备选方案
 */

// 检查Babylon.js是否已加载
function checkBabylonLoaded() {
    return typeof BABYLON !== 'undefined';
}

// 尝试从多个CDN源加载Babylon.js
async function loadBabylonFromCDN() {
    const cdnSources = [
        'https://cdn.jsdelivr.net/npm/@babylonjs/core@6.0.0/babylon.js',
        'https://unpkg.com/@babylonjs/core@6.0.0/babylon.js',
        'https://cdnjs.cloudflare.com/ajax/libs/babylonjs/6.0.0/babylon.js',
        'https://cdn.babylonjs.com/babylon.js'
    ];

    for (const cdnUrl of cdnSources) {
        try {
            console.log(`尝试从 ${cdnUrl} 加载Babylon.js...`);
            await loadScript(cdnUrl);
            if (checkBabylonLoaded()) {
                console.log('Babylon.js加载成功');
                return true;
            }
        } catch (error) {
            console.warn(`从 ${cdnUrl} 加载失败:`, error);
        }
    }
    return false;
}

// 动态加载脚本
function loadScript(src) {
    return new Promise((resolve, reject) => {
        const script = document.createElement('script');
        script.src = src;
        script.onload = resolve;
        script.onerror = reject;
        document.head.appendChild(script);
    });
}

// 加载Babylon.js相关模块
async function loadBabylonModules() {
    if (!checkBabylonLoaded()) {
        console.error('Babylon.js核心库未加载');
        return false;
    }

    const modules = [
        { name: 'loaders', url: 'https://cdn.jsdelivr.net/npm/@babylonjs/loaders@6.0.0/babylonjs.loaders.min.js' },
        { name: 'materials', url: 'https://cdn.jsdelivr.net/npm/@babylonjs/materials@6.0.0/babylonjs.materials.min.js' },
        { name: 'procedural-textures', url: 'https://cdn.jsdelivr.net/npm/@babylonjs/procedural-textures@6.0.0/babylonjs.proceduralTextures.min.js' },
        { name: 'gui', url: 'https://cdn.jsdelivr.net/npm/@babylonjs/gui@6.0.0/babylonjs.gui.min.js' }
    ];

    for (const module of modules) {
        try {
            await loadScript(module.url);
            console.log(`${module.name} 模块加载成功`);
        } catch (error) {
            console.warn(`${module.name} 模块加载失败:`, error);
        }
    }

    return true;
}

// 初始化Babylon.js
async function initBabylon() {
    console.log('开始初始化Babylon.js...');
    
    // 如果已经加载，直接返回
    if (checkBabylonLoaded()) {
        console.log('Babylon.js已加载，跳过初始化');
        return true;
    }

    // 尝试从CDN加载
    const cdnSuccess = await loadBabylonFromCDN();
    if (cdnSuccess) {
        await loadBabylonModules();
        return true;
    }

    // CDN加载失败，显示错误信息
    console.error('所有CDN源都无法访问Babylon.js');
    showBabylonError();
    return false;
}

// 显示Babylon.js加载错误
function showBabylonError() {
    const errorDiv = document.createElement('div');
    errorDiv.style.cssText = `
        position: fixed;
        top: 50%;
        left: 50%;
        transform: translate(-50%, -50%);
        background: #f8d7da;
        color: #721c24;
        padding: 20px;
        border: 1px solid #f5c6cb;
        border-radius: 8px;
        z-index: 10000;
        text-align: center;
        max-width: 400px;
    `;
    
    errorDiv.innerHTML = `
        <h3>3D查看器加载失败</h3>
        <p>无法加载Babylon.js 3D引擎，3D查看功能将不可用。</p>
        <p>可能的原因：</p>
        <ul style="text-align: left; margin: 10px 0;">
            <li>网络连接问题</li>
            <li>CDN服务暂时不可用</li>
            <li>浏览器安全策略限制</li>
        </ul>
        <button onclick="this.parentElement.remove()" style="
            background: #dc3545;
            color: white;
            border: none;
            padding: 8px 16px;
            border-radius: 4px;
            cursor: pointer;
        ">关闭</button>
    `;
    
    document.body.appendChild(errorDiv);
}

// 导出到全局作用域
window.BabylonFallback = {
    init: initBabylon,
    checkLoaded: checkBabylonLoaded,
    loadModules: loadBabylonModules
};

// 自动初始化
document.addEventListener('DOMContentLoaded', () => {
    // 延迟一点时间再初始化，确保页面完全加载
    setTimeout(() => {
        initBabylon();
    }, 1000);
});
