// 3D 模型查看器 - 基于 Babylon.js
class ModelViewer {
    constructor() {
        this.canvas = null;
        this.engine = null;
        this.scene = null;
        this.camera = null;
        this.light = null;
        this.model = null;
        this.animationGroups = [];
        this.currentAnimation = null;
        this.isLoading = false;
        this.modelInfo = {};
        
        this.init();
    }

    async init() {
        try {
            // 获取 URL 参数
            const urlParams = new URLSearchParams(window.location.search);
            const modelTitle = urlParams.get('title') || '未命名模型';
            const modelUrl = urlParams.get('url') || '';
            const modelId = urlParams.get('id') || '';

            // 设置标题
            document.getElementById('modelTitle').textContent = modelTitle + ' (测试模式)';

            // 检查 WebGL 支持
            if (!BABYLON.Engine.isSupported()) {
                throw new Error('您的浏览器不支持 WebGL，无法显示 3D 模型');
            }

            // 获取画布元素
            this.canvas = document.getElementById('renderCanvas');
            if (!this.canvas) {
                throw new Error('找不到渲染画布元素');
            }

            // 设置画布尺寸
            this.canvas.width = this.canvas.offsetWidth;
            this.canvas.height = this.canvas.offsetHeight;

            // 尝试创建 WebGL 上下文
            try {
                this.engine = new BABYLON.Engine(this.canvas, true, {
                    preserveDrawingBuffer: true,
                    stencil: true,
                    antialias: true
                });
            } catch (webglError) {
                console.error('WebGL 初始化失败:', webglError);
                throw new Error('WebGL 初始化失败，请检查浏览器设置或尝试使用其他浏览器');
            }

            // 创建场景
            this.scene = new BABYLON.Scene(this.engine);

            // 设置场景
            this.setupScene();
            this.setupCamera();
            this.setupLighting();
            this.setupControls();
            this.setupEventListeners();

            // 暂时禁用模型加载，直接创建测试立方体
            console.log('模型预览功能暂时禁用，创建测试立方体');
            this.createTestCube();
            
            // 注释掉原有的模型加载逻辑
            /*
            if (modelUrl && modelUrl.trim() !== '') {
                await this.loadModel(modelUrl);
            } else if (modelId && modelId.trim() !== '') {
                await this.loadModel(`/api/ai3d/models/${modelId}`);
            } else {
                // 创建默认测试立方体
                console.log('没有指定模型，创建测试立方体');
                this.createTestCube();
            }
            */

            // 开始渲染循环
            this.engine.runRenderLoop(() => {
                this.scene.render();
            });

            // 处理窗口大小变化
            window.addEventListener('resize', () => {
                this.engine.resize();
            });

            console.log('3D 查看器初始化成功');

        } catch (error) {
            console.error('初始化失败:', error);
            this.showError('初始化失败: ' + error.message);
            
            // 显示详细的错误信息
            const errorDetails = document.createElement('div');
            errorDetails.className = 'error-details';
            errorDetails.innerHTML = `
                <h3>错误详情</h3>
                <p><strong>错误信息:</strong> ${error.message}</p>
                <p><strong>可能的解决方案:</strong></p>
                <ul>
                    <li>确保您的浏览器支持 WebGL</li>
                    <li>尝试使用 Chrome、Firefox 或 Edge 浏览器</li>
                    <li>检查浏览器是否启用了硬件加速</li>
                    <li>如果使用企业网络，请检查是否有安全策略限制</li>
                </ul>
                <button onclick="location.reload()" class="btn btn-primary">重新加载</button>
            `;
            document.body.appendChild(errorDetails);
        }
    }

    setupScene() {
        // 设置场景背景
        this.scene.clearColor = new BABYLON.Color4(0.1, 0.1, 0.1, 1);
        
        // 启用阴影
        this.scene.shadowsEnabled = true;
        
        // 创建简单的天空盒（使用颜色渐变而不是外部纹理）
        const skybox = BABYLON.MeshBuilder.CreateBox("skyBox", {size: 1000}, this.scene);
        const skyboxMaterial = new BABYLON.StandardMaterial("skyBox", this.scene);
        skyboxMaterial.backFaceCulling = false;
        skyboxMaterial.reflectionTexture = new BABYLON.CubeTexture("", this.scene);
        skyboxMaterial.reflectionTexture.coordinatesMode = BABYLON.Texture.SKYBOX_MODE;
        skyboxMaterial.diffuseColor = new BABYLON.Color3(0, 0, 0);
        skyboxMaterial.specularColor = new BABYLON.Color3(0, 0, 0);
        skybox.material = skyboxMaterial;

        // 添加地面（可选）
        const ground = BABYLON.MeshBuilder.CreateGround("ground", {
            width: 100,
            height: 100
        }, this.scene);
        
        const groundMaterial = new BABYLON.StandardMaterial("groundMaterial", this.scene);
        groundMaterial.diffuseColor = new BABYLON.Color3(0.2, 0.2, 0.2);
        groundMaterial.specularColor = new BABYLON.Color3(0.1, 0.1, 0.1);
        ground.receiveShadows = true;
        ground.material = groundMaterial;
    }

    setupCamera() {
        // 创建轨道相机
        this.camera = new BABYLON.ArcRotateCamera("camera", 0, Math.PI / 3, 10, BABYLON.Vector3.Zero(), this.scene);
        this.camera.attachControl(this.canvas, true);
        this.camera.lowerRadiusLimit = 2;
        this.camera.upperRadiusLimit = 50;
        this.camera.wheelDeltaPercentage = 0.01;
        this.camera.panningSensibility = 1000;
        this.camera.rotationSensibility = 1000;
    }

    setupLighting() {
        // 环境光
        const ambientLight = new BABYLON.HemisphericLight("ambientLight", 
            new BABYLON.Vector3(0, 1, 0), this.scene);
        ambientLight.intensity = 0.3;
        ambientLight.diffuse = new BABYLON.Color3(1, 1, 1);
        ambientLight.specular = new BABYLON.Color3(0.5, 0.5, 0.5);
        ambientLight.groundColor = new BABYLON.Color3(0.2, 0.2, 0.3);

        // 方向光
        this.light = new BABYLON.DirectionalLight("directionalLight", 
            new BABYLON.Vector3(-1, -2, -1), this.scene);
        this.light.intensity = 1.0;
        this.light.position = new BABYLON.Vector3(20, 40, 20);
        this.light.shadowMinZ = 1;
        this.light.shadowMaxZ = 100;
        this.light.shadowFrustumSize = 50;

        // 设置阴影
        const shadowGenerator = new BABYLON.ShadowGenerator(1024, this.light);
        shadowGenerator.useBlurExponentialShadowMap = true;
        shadowGenerator.blurKernel = 32;
        this.shadowGenerator = shadowGenerator;
    }

    setupControls() {
        // 相机模式控制
        document.getElementById('cameraMode').addEventListener('change', (e) => {
            this.changeCameraMode(e.target.value);
        });

        // 渲染质量控制
        document.getElementById('renderQuality').addEventListener('change', (e) => {
            this.changeRenderQuality(e.target.value);
        });

        // 光照控制
        document.getElementById('ambientIntensity').addEventListener('input', (e) => {
            const value = parseFloat(e.target.value);
            document.getElementById('ambientValue').textContent = value.toFixed(1);
            this.scene.lights[0].intensity = value;
        });

        document.getElementById('directionalIntensity').addEventListener('input', (e) => {
            const value = parseFloat(e.target.value);
            document.getElementById('directionalValue').textContent = value.toFixed(1);
            this.light.intensity = value;
        });

        document.getElementById('enableShadows').addEventListener('change', (e) => {
            this.scene.shadowsEnabled = e.target.checked;
        });

        // 材质控制
        document.getElementById('metallic').addEventListener('input', (e) => {
            const value = parseFloat(e.target.value);
            document.getElementById('metallicValue').textContent = value.toFixed(1);
            this.updateMaterialProperties('metallic', value);
        });

        document.getElementById('roughness').addEventListener('input', (e) => {
            const value = parseFloat(e.target.value);
            document.getElementById('roughnessValue').textContent = value.toFixed(1);
            this.updateMaterialProperties('roughness', value);
        });

        // 动画控制
        document.getElementById('playAnimation').addEventListener('click', () => {
            this.playAnimation();
        });

        document.getElementById('pauseAnimation').addEventListener('click', () => {
            this.pauseAnimation();
        });

        document.getElementById('resetAnimation').addEventListener('click', () => {
            this.resetAnimation();
        });
    }

    setupEventListeners() {
        // 返回按钮
        document.getElementById('backBtn').addEventListener('click', () => {
            window.history.back();
        });

        // 全屏按钮
        document.getElementById('fullscreenBtn').addEventListener('click', () => {
            this.toggleFullscreen();
        });

        // 截图按钮
        document.getElementById('screenshotBtn').addEventListener('click', () => {
            this.takeScreenshot();
        });

        // 下载按钮
        document.getElementById('downloadBtn').addEventListener('click', () => {
            this.downloadModel();
        });

        // 重试按钮
        document.getElementById('retryBtn').addEventListener('click', () => {
            location.reload();
        });
    }

    async loadModel(modelUrl) {
        this.showLoading(true);
        this.showError('');

        try {
            console.log('开始加载模型:', modelUrl);

            // 验证模型 URL
            if (!modelUrl || modelUrl.trim() === '') {
                throw new Error('模型 URL 为空');
            }

            // 检查是否是有效的 URL 或文件路径
            if (!modelUrl.startsWith('http') && !modelUrl.startsWith('/') && !modelUrl.startsWith('./')) {
                throw new Error('无效的模型路径');
            }

            // 根据文件扩展名选择加载器
            const fileExtension = modelUrl.split('.').pop().toLowerCase();
            let result;

            // 使用正确的 SceneLoader API
            switch (fileExtension) {
                case 'glb':
                case 'gltf':
                    result = await BABYLON.SceneLoader.ImportMeshAsync("", "", modelUrl, this.scene);
                    break;
                case 'obj':
                    result = await BABYLON.SceneLoader.ImportMeshAsync("", "", modelUrl, this.scene);
                    break;
                case 'fbx':
                    result = await BABYLON.SceneLoader.ImportMeshAsync("", "", modelUrl, this.scene);
                    break;
                case 'stl':
                    result = await BABYLON.SceneLoader.ImportMeshAsync("", "", modelUrl, this.scene);
                    break;
                default:
                    throw new Error(`不支持的文件格式: ${fileExtension}`);
            }

            if (result.meshes.length > 0) {
                this.model = result.meshes[0];
                this.setupModel();
                this.showLoading(false);
                console.log('模型加载成功');
            } else {
                throw new Error('模型加载失败：没有找到网格');
            }

        } catch (error) {
            console.error('模型加载失败:', error);
            
            // 显示错误信息
            let errorMessage = '模型加载失败: ' + error.message;
            
            // 根据错误类型提供更具体的错误信息
            if (error.message.includes('RangeError: Invalid typed array length')) {
                errorMessage = '模型文件损坏或格式不正确，请检查文件完整性';
            } else if (error.message.includes('404') || error.message.includes('Not Found')) {
                errorMessage = '模型文件不存在，请检查文件路径';
            } else if (error.message.includes('CORS') || error.message.includes('Access-Control')) {
                errorMessage = '跨域访问被阻止，请检查服务器配置';
            }
            
            this.showError(errorMessage);
            this.showLoading(false);
            
            // 自动创建测试立方体作为回退
            console.log('创建测试立方体作为回退');
            this.createTestCube();
        }
    }

    createTestCube() {
        console.log('创建测试立方体');
        
        // 创建一个简单的立方体作为测试模型
        this.model = BABYLON.MeshBuilder.CreateBox("testCube", {
            size: 2,
            height: 2,
            width: 2,
            depth: 2
        }, this.scene);
        
        // 创建材质
        const material = new BABYLON.StandardMaterial("cubeMaterial", this.scene);
        material.diffuseColor = new BABYLON.Color3(0.4, 0.6, 0.8);
        material.specularColor = new BABYLON.Color3(0.2, 0.2, 0.2);
        material.emissiveColor = new BABYLON.Color3(0.1, 0.1, 0.1);
        this.model.material = material;
        
        // 设置阴影
        this.model.receiveShadows = true;
        if (this.shadowGenerator) {
            this.shadowGenerator.addShadowCaster(this.model);
        }
        
        // 设置相机位置
        this.camera.radius = 5;
        this.camera.target = BABYLON.Vector3.Zero();
        
        this.showLoading(false);
        console.log('测试立方体创建成功');
        
        // 显示模型信息
        this.showModelInfo();
    }

    setupModel() {
        if (!this.model) return;

        // 获取模型边界框
        const boundingBox = this.model.getHierarchyBoundingVectors();
        const modelSize = boundingBox.max.subtract(boundingBox.min);
        const maxDimension = Math.max(modelSize.x, modelSize.y, modelSize.z);

        // 调整相机位置
        const distance = maxDimension * 2;
        this.camera.radius = distance;
        this.camera.target = boundingBox.center();

        // 设置阴影
        this.model.getChildMeshes().forEach(mesh => {
            if (mesh.material) {
                mesh.receiveShadows = true;
                this.shadowGenerator.addShadowCaster(mesh);
            }
        });

        // 获取动画组
        this.animationGroups = this.scene.animationGroups || [];
        if (this.animationGroups.length > 0) {
            this.currentAnimation = this.animationGroups[0];
            console.log(`找到 ${this.animationGroups.length} 个动画组`);
        }

        // 显示模型信息
        this.showModelInfo();
    }

    showModelInfo() {
        if (!this.model) return;

        let infoHtml = '';
        
        if (this.model.name === 'testCube') {
            // 测试立方体信息
            infoHtml = `
                <h4>测试模型信息</h4>
                <p><strong>类型:</strong> 测试立方体</p>
                <p><strong>尺寸:</strong> 2 × 2 × 2</p>
                <p><strong>顶点数:</strong> 8</p>
                <p><strong>三角形数:</strong> 12</p>
                <p><strong>动画数:</strong> 0</p>
                <div style="margin-top: 10px; padding: 10px; background-color: #f8f9fa; border-radius: 5px; border-left: 4px solid #007bff;">
                    <p style="margin: 0; color: #6c757d; font-size: 14px;">
                        <strong>提示:</strong> 模型预览功能暂时禁用，当前显示的是测试立方体。您可以测试3D查看器的各项功能。
                    </p>
                </div>
            `;
        } else {
            // 真实模型信息
            const boundingBox = this.model.getHierarchyBoundingVectors();
            const modelSize = boundingBox.max.subtract(boundingBox.min);
            const vertexCount = this.model.getTotalVertices();
            const triangleCount = this.model.getTotalIndices() / 3;

            infoHtml = `
                <h4>模型信息</h4>
                <p><strong>尺寸:</strong> ${modelSize.x.toFixed(2)} × ${modelSize.y.toFixed(2)} × ${modelSize.z.toFixed(2)}</p>
                <p><strong>顶点数:</strong> ${vertexCount.toLocaleString()}</p>
                <p><strong>三角形数:</strong> ${triangleCount.toLocaleString()}</p>
                <p><strong>动画数:</strong> ${this.animationGroups.length}</p>
            `;
        }

        // 创建或更新模型信息面板
        let modelInfoPanel = document.querySelector('.model-info');
        if (!modelInfoPanel) {
            modelInfoPanel = document.createElement('div');
            modelInfoPanel.className = 'model-info';
            document.querySelector('.viewer-container').appendChild(modelInfoPanel);
        }
        modelInfoPanel.innerHTML = infoHtml;
    }

    changeCameraMode(mode) {
        const currentPosition = this.camera.position.clone();
        const currentTarget = this.camera.target.clone();

        switch (mode) {
            case 'arc':
                // 已经是轨道相机，无需改变
                break;
            case 'free':
                this.camera = new BABYLON.FreeCamera("freeCamera", currentPosition, this.scene);
                this.camera.attachControl(this.canvas, true);
                break;
            case 'follow':
                // 创建跟随相机
                this.camera = new BABYLON.FollowCamera("followCamera", currentPosition, this.scene);
                this.camera.attachControl(this.canvas, true);
                if (this.model) {
                    this.camera.lockedTarget = this.model;
                }
                break;
        }
    }

    changeRenderQuality(quality) {
        switch (quality) {
            case 'low':
                this.engine.setHardwareScalingLevel(2);
                break;
            case 'medium':
                this.engine.setHardwareScalingLevel(1);
                break;
            case 'high':
                this.engine.setHardwareScalingLevel(0.5);
                break;
        }
    }

    updateMaterialProperties(property, value) {
        if (!this.model) return;

        this.model.getChildMeshes().forEach(mesh => {
            if (mesh.material && mesh.material.metallicTexture) {
                switch (property) {
                    case 'metallic':
                        mesh.material.metallic = value;
                        break;
                    case 'roughness':
                        mesh.material.roughness = value;
                        break;
                }
            }
        });
    }

    playAnimation() {
        if (this.currentAnimation) {
            this.currentAnimation.play();
        }
    }

    pauseAnimation() {
        if (this.currentAnimation) {
            this.currentAnimation.pause();
        }
    }

    resetAnimation() {
        if (this.currentAnimation) {
            this.currentAnimation.reset();
        }
    }

    toggleFullscreen() {
        const container = document.querySelector('.viewer-container');
        if (!document.fullscreenElement) {
            container.requestFullscreen().catch(err => {
                console.error('全屏请求失败:', err);
            });
            container.classList.add('fullscreen');
        } else {
            document.exitFullscreen();
            container.classList.remove('fullscreen');
        }
    }

    takeScreenshot() {
        BABYLON.Tools.CreateScreenshot(this.engine, this.camera, {
            width: 1920,
            height: 1080
        }, (data) => {
            const link = document.createElement('a');
            link.download = `screenshot_${Date.now()}.png`;
            link.href = data;
            link.click();
        });
    }

    downloadModel() {
        const urlParams = new URLSearchParams(window.location.search);
        const modelUrl = urlParams.get('url');
        
        if (modelUrl) {
            const link = document.createElement('a');
            link.download = modelUrl.split('/').pop();
            link.href = modelUrl;
            link.click();
        } else {
            alert('无法获取模型下载链接');
        }
    }

    showLoading(show) {
        const loadingIndicator = document.getElementById('loadingIndicator');
        if (show) {
            loadingIndicator.style.display = 'flex';
        } else {
            loadingIndicator.style.display = 'none';
        }
    }

    showError(message) {
        if (!message || message.trim() === '') {
            // 隐藏错误消息
            const errorMessage = document.getElementById('errorMessage');
            if (errorMessage) {
                errorMessage.style.display = 'none';
            }
            return;
        }

        const errorMessage = document.getElementById('errorMessage');
        const errorText = document.getElementById('errorText');
        
        if (errorMessage && errorText) {
            errorText.textContent = message;
            errorMessage.style.display = 'flex';
            
            // 3秒后自动隐藏错误消息（除非是严重错误）
            if (!message.includes('损坏') && !message.includes('不存在')) {
                setTimeout(() => {
                    errorMessage.style.display = 'none';
                }, 3000);
            }
        } else {
            // 如果错误消息元素不存在，使用 console 输出
            console.error('错误消息元素未找到，显示错误:', message);
        }
    }

    // 性能监控
    startPerformanceMonitoring() {
        const performanceIndicator = document.createElement('div');
        performanceIndicator.className = 'performance-indicator';
        document.querySelector('.viewer-container').appendChild(performanceIndicator);

        setInterval(() => {
            const fps = this.engine.getFps();
            const drawCalls = this.engine.drawCalls;
            performanceIndicator.textContent = `FPS: ${fps.toFixed(1)} | Draw Calls: ${drawCalls}`;
        }, 1000);
    }
}

// 页面加载完成后初始化查看器
document.addEventListener('DOMContentLoaded', () => {
    new ModelViewer();
});

// 添加键盘快捷键
document.addEventListener('keydown', (e) => {
    switch (e.key) {
        case 'Escape':
            if (document.fullscreenElement) {
                document.exitFullscreen();
            }
            break;
        case 'f':
        case 'F':
            if (e.ctrlKey) {
                e.preventDefault();
                document.querySelector('#fullscreenBtn').click();
            }
            break;
        case 's':
        case 'S':
            if (e.ctrlKey) {
                e.preventDefault();
                document.querySelector('#screenshotBtn').click();
            }
            break;
        case 'd':
        case 'D':
            if (e.ctrlKey) {
                e.preventDefault();
                document.querySelector('#downloadBtn').click();
            }
            break;
    }
}); 