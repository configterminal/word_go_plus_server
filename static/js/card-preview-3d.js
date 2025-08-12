/**
 * 卡片3D预览器
 * 轻量级3D预览，专门用于模型卡片的悬停预览
 */

class CardPreview3D {
    constructor(canvas) {
        this.canvas = canvas;
        this.engine = null;
        this.scene = null;
        this.camera = null;
        this.light = null;
        this.model = null;
        this.isInitialized = false;
        this.rotationSpeed = 0.01;
        this.currentRotation = 0;
        
        this.init();
    }
    
    /**
     * 初始化3D预览器
     */
    init() {
        try {
            // 检查Babylon.js是否可用
            if (typeof BABYLON === 'undefined') {
                throw new Error('Babylon.js未加载');
            }
            
            // 设置画布尺寸
            this.resizeCanvas();
            
            // 创建Babylon.js引擎
            this.engine = new BABYLON.Engine(this.canvas, true, {
                preserveDrawingBuffer: true,
                stencil: true,
                antialias: false, // 关闭抗锯齿以提高性能
                powerPreference: "high-performance" // 优先使用高性能GPU
            });
            
            // 创建场景
            this.scene = new BABYLON.Scene(this.engine);
            
            // 设置相机
            this.setupCamera();
            
            // 设置光照
            this.setupLighting();
            
            // 设置环境
            this.setupEnvironment();
            
            // 设置渲染循环
            this.setupRenderLoop();
            
            // 设置事件监听
            this.setupEventListeners();
            
            this.isInitialized = true;
            console.log('CardPreview3D初始化成功');
            
        } catch (error) {
            console.error('CardPreview3D初始化失败:', error);
        }
    }
    
    /**
     * 调整画布尺寸
     */
    resizeCanvas() {
        const container = this.canvas.parentElement;
        const rect = container.getBoundingClientRect();
        this.canvas.width = rect.width;
        this.canvas.height = rect.height;
        
        // 如果引擎存在，调整渲染尺寸
        if (this.engine) {
            this.engine.resize();
        }
    }
    
    /**
     * 设置相机
     */
    setupCamera() {
        // 创建轨道相机，启用用户控制
        this.camera = new BABYLON.ArcRotateCamera(
            "cardCamera",
            0, // alpha
            Math.PI / 3, // beta
            8, // radius
            BABYLON.Vector3.Zero(),
            this.scene
        );
        
        // 启用相机控制，但限制范围
        this.camera.lowerRadiusLimit = 3;
        this.camera.upperRadiusLimit = 20;
        this.camera.lowerBetaLimit = 0.1;
        this.camera.upperBetaLimit = Math.PI - 0.1;
        this.camera.wheelDeltaPercentage = 0.01;
        this.camera.panningSensibility = 1000;
        this.camera.angularSensibilityX = 1000;
        this.camera.angularSensibilityY = 1000;
        
        // 附加相机控制到画布
        this.camera.attachControl(this.canvas, true);
        
        // 添加触摸支持
        this.camera.touchAngularSensibility = 1000;
        this.camera.touchMoveSensibility = 1000;
    }
    
    /**
     * 设置光照
     */
    setupLighting() {
        // 环境光
        const ambientLight = new BABYLON.HemisphericLight(
            "cardAmbientLight",
            new BABYLON.Vector3(0, 1, 0),
            this.scene
        );
        ambientLight.intensity = 0.4;
        ambientLight.diffuse = new BABYLON.Color3(1, 1, 1);
        ambientLight.groundColor = new BABYLON.Color3(0.2, 0.2, 0.3);
        
        // 主光源
        this.light = new BABYLON.DirectionalLight(
            "cardMainLight",
            new BABYLON.Vector3(-1, -2, -1),
            this.scene
        );
        this.light.intensity = 0.8;
        this.light.position = new BABYLON.Vector3(10, 20, 10);
    }
    
    /**
     * 设置环境
     */
    setupEnvironment() {
        // 设置背景色为透明
        this.scene.clearColor = new BABYLON.Color4(0, 0, 0, 0);
        
        // 不添加网格，让3D预览更干净
        // 如果需要参考线，可以在这里添加
    }
    
    /**
     * 设置渲染循环
     */
    setupRenderLoop() {
        this.engine.runRenderLoop(() => {
            // 用户手动控制相机，不需要自动旋转
            this.scene.render();
        });
    }
    
    /**
     * 设置事件监听
     */
    setupEventListeners() {
        // 窗口大小改变时调整画布大小
        window.addEventListener('resize', () => {
            if (this.engine) {
                this.resizeCanvas();
                this.engine.resize();
            }
        });
    }
    
    /**
     * 加载3D模型
     */
    async loadModel(modelUrl) {
        if (!this.isInitialized) {
            console.error('CardPreview3D未初始化');
            return false;
        }
        
        try {
            // 清除之前的模型
            this.clearModel();
            
            // 加载模型
            const result = await BABYLON.SceneLoader.ImportMeshAsync(
                "",
                "",
                modelUrl,
                this.scene
            );
            
            if (result.meshes.length > 0) {
                this.model = result.meshes[0];
                
                // 设置模型属性
                this.setupModel();
                
                console.log('卡片预览模型加载成功:', modelUrl);
                return true;
            } else {
                throw new Error('模型加载失败：没有找到网格');
            }
            
        } catch (error) {
            console.error('卡片预览模型加载失败:', error);
            return false;
        }
    }
    
    /**
     * 设置模型属性
     */
    setupModel() {
        if (!this.model) return;
        
        try {
            console.log('开始设置模型属性，模型类型:', typeof this.model);
            
            // 计算模型边界框 - 兼容不同版本的Babylon.js
            let boundingBox;
            if (this.model.getHierarchyBoundingBoxes && typeof this.model.getHierarchyBoundingBoxes === 'function') {
                try {
                    boundingBox = this.model.getHierarchyBoundingBoxes();
                    console.log('使用getHierarchyBoundingBoxes获取边界框');
                } catch (error) {
                    console.warn('getHierarchyBoundingBoxes调用失败:', error);
                    boundingBox = null;
                }
            }
            
            if (!boundingBox && this.model.getBoundingInfo && typeof this.model.getBoundingInfo === 'function') {
                try {
                    boundingBox = this.model.getBoundingInfo();
                    console.log('使用getBoundingInfo获取边界框');
                } catch (error) {
                    console.warn('getBoundingInfo调用失败:', error);
                    boundingBox = null;
                }
            }
            
            if (!boundingBox) {
                console.log('无法获取边界框信息，使用默认相机设置');
                this.camera.radius = 8;
                this.camera.target = BABYLON.Vector3.Zero();
                return;
            }
            
            const min = boundingBox.min || boundingBox.boundingBox?.min;
            const max = boundingBox.max || boundingBox.boundingBox?.max;
            
            if (!min || !max) {
                console.log('边界框数据无效，使用默认相机设置');
                this.camera.radius = 8;
                this.camera.target = BABYLON.Vector3.Zero();
                return;
            }
            
            // 计算模型中心点
            const center = new BABYLON.Vector3(
                (min.x + max.x) / 2,
                (min.y + max.y) / 2,
                (min.z + max.z) / 2
            );
            
            // 计算模型大小
            const size = new BABYLON.Vector3(
                max.x - min.x,
                max.y - min.y,
                max.z - min.z
            );
            
            // 调整相机位置
            const maxDimension = Math.max(size.x, size.y, size.z);
            this.camera.radius = Math.max(5, maxDimension * 1.5);
            this.camera.target = center;
            
            console.log('模型设置完成，相机半径:', this.camera.radius, '目标:', this.camera.target);
            
            // 设置模型材质
            this.setupModelMaterials();
            
        } catch (error) {
            console.warn('设置卡片预览模型时出错，使用默认设置:', error);
            this.camera.radius = 8;
            this.camera.target = BABYLON.Vector3.Zero();
        }
    }
    
    /**
     * 设置模型材质
     */
    setupModelMaterials() {
        if (!this.model) return;
        
        try {
            // 检查模型是否有子网格方法
            if (this.model.getChildMeshes && typeof this.model.getChildMeshes === 'function') {
                const childMeshes = this.model.getChildMeshes();
                if (childMeshes && childMeshes.length > 0) {
                    childMeshes.forEach(mesh => {
                        if (mesh && mesh.material) {
                            // 设置材质属性
                            mesh.material.backFaceCulling = false;
                            if (mesh.material.alphaMode !== undefined) {
                                mesh.material.alphaMode = BABYLON.Engine.ALPHA_COMBINE;
                            }
                        }
                    });
                }
            }
            
            // 如果模型本身有材质，也设置一下
            if (this.model.material) {
                this.model.material.backFaceCulling = false;
                if (this.model.material.alphaMode !== undefined) {
                    this.model.material.alphaMode = BABYLON.Engine.ALPHA_COMBINE;
                }
            }
        } catch (error) {
            console.warn('设置模型材质时出错:', error);
        }
    }
    
    /**
     * 清除模型
     */
    clearModel() {
        if (this.model) {
            this.model.dispose();
            this.model = null;
        }
        this.currentRotation = 0;
    }
    
    /**
     * 设置旋转速度
     */
    setRotationSpeed(speed) {
        this.rotationSpeed = speed;
    }
    
    /**
     * 暂停/恢复旋转
     */
    setRotationPaused(paused) {
        if (paused) {
            this.rotationSpeed = 0;
        } else {
            this.rotationSpeed = 0.01;
        }
    }
    
    /**
     * 销毁预览器
     */
    dispose() {
        console.log('CardPreview3D.dispose() 被调用，调用栈:', new Error().stack);
        
        if (this.model) {
            this.clearModel();
        }
        
        if (this.scene) {
            this.scene.dispose();
        }
        
        if (this.engine) {
            this.engine.dispose();
        }
        
        this.isInitialized = false;
        console.log('CardPreview3D已销毁');
    }
}

// 导出到全局作用域
window.CardPreview3D = CardPreview3D;
