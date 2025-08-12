// Babylon.js 本地文件加载器
// 由于我们已经下载了所有必要的Babylon.js文件到本地，不再需要CDN回退逻辑

console.log('Babylon.js本地文件加载器已加载');

// 检查Babylon.js是否已加载
function checkBabylonLoaded() {
    return typeof BABYLON !== 'undefined' && 
           typeof BABYLON.Engine !== 'undefined' &&
           typeof BABYLON.Scene !== 'undefined';
}

// 等待Babylon.js加载完成
function waitForBabylon() {
    return new Promise((resolve) => {
        if (checkBabylonLoaded()) {
            resolve(true);
            return;
        }
        
        // 检查本地文件是否加载完成
        const checkInterval = setInterval(() => {
            if (checkBabylonLoaded()) {
                clearInterval(checkInterval);
                console.log('Babylon.js本地文件加载完成');
                resolve(true);
            }
        }, 100);
        
        // 设置超时，防止无限等待
        setTimeout(() => {
            clearInterval(checkInterval);
            console.warn('Babylon.js加载超时');
            resolve(false);
        }, 10000);
    });
}

// 初始化Babylon.js（现在只是等待本地文件加载）
async function initBabylon() {
    console.log('等待Babylon.js本地文件加载...');
    const success = await waitForBabylon();
    if (success) {
        console.log('Babylon.js初始化成功');
        return true;
    } else {
        console.error('Babylon.js本地文件加载失败');
        return false;
    }
}

// 导出函数供其他模块使用
window.BabylonLoader = {
    initBabylon,
    checkBabylonLoaded,
    waitForBabylon
};
