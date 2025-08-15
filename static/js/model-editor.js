/**
 * 3D模型编辑查看器
 * 基于ModelViewer扩展，提供完整的模型编辑功能
 */

class ModelEditor {
    constructor() {
        this.modelViewer = null;
        this.currentModel = null;
        this.materials = new Map();
        this.isEditing = false;
        this.fpsCounter = 0;
        this.lastTime = 0;
        
        // 比例尺相关属性
        this.scaleBar = null;
        this.scaleBarUI = null; // 保存对UI纹理的引用
        this.scaleBarEnabled = true;
        this.scaleUnit = 'm';
        this.scaleLength = 1.0; // 网格精度（每格大小）
        this.scalePosition = 'bottom-left';
        this.scaleColor = '#00d4ff';
        this.gridSize = 1.0; // 网格大小（内部记录）
        this.isUpdatingGrid = false; // 防止递归调用的标志
        
        this.init();
    }
    
    /**
     * 初始化编辑器
     */
    init() {
        try {
            console.log('初始化3D模型编辑器...');
            
            // 初始化ModelViewer
            this.modelViewer = new ModelViewer('modelViewerCanvas');
            
            // 绑定事件监听器
            this.bindEventListeners();
            
            // 初始化UI状态
            this.initializeUI();
            
            // 启动性能监控
            this.startPerformanceMonitoring();
            
            // 初始化网格覆盖范围信息
            this.updateGridCoverageInfo();
            
            console.log('3D模型编辑器初始化完成');
            
        } catch (error) {
            console.error('初始化3D模型编辑器失败:', error);
            this.showError('初始化失败: ' + error.message);
        }
    }
    
    /**
     * 绑定事件监听器
     */
    bindEventListeners() {
        // 文件操作
        const openModelBtn = document.getElementById('openModelBtn');
        const saveModelBtn = document.getElementById('saveModelBtn');
        const exportModelBtn = document.getElementById('exportModelBtn');
        
        if (openModelBtn) openModelBtn.addEventListener('click', () => this.openModel());
        if (saveModelBtn) saveModelBtn.addEventListener('click', () => this.saveModel());
        if (exportModelBtn) exportModelBtn.addEventListener('click', () => this.exportModel());
        
        // 视图控制
        const resetViewBtn = document.getElementById('resetViewBtn');
        const fitToViewBtn = document.getElementById('fitToViewBtn');
        const fullscreenBtn = document.getElementById('fullscreenBtn');
        const screenshotBtn = document.getElementById('screenshotBtn');
        
        if (resetViewBtn) resetViewBtn.addEventListener('click', () => this.resetView());
        if (fitToViewBtn) fitToViewBtn.addEventListener('click', () => this.fitToView());
        if (fullscreenBtn) fullscreenBtn.addEventListener('click', () => this.toggleFullscreen());
        if (screenshotBtn) screenshotBtn.addEventListener('click', () => this.takeScreenshot());
        
        // 相机模式
        const cameraMode = document.getElementById('cameraMode');
        if (cameraMode) cameraMode.addEventListener('change', (e) => this.changeCameraMode(e.target.value));
        
        // 渲染模式
        const solidMode = document.getElementById('solidMode');
        const wireframeMode = document.getElementById('wireframeMode');
        const pointsMode = document.getElementById('pointsMode');
        
        if (solidMode) solidMode.addEventListener('click', () => this.setRenderMode('solid'));
        if (wireframeMode) wireframeMode.addEventListener('click', () => this.setRenderMode('wireframe'));
        if (pointsMode) pointsMode.addEventListener('click', () => this.setRenderMode('points'));
        
        // 显示选项
        const showGrid = document.getElementById('showGrid');
        const showAxes = document.getElementById('showAxes');
        const showBoundingBox = document.getElementById('showBoundingBox');
        
        if (showGrid) showGrid.addEventListener('change', (e) => this.toggleGrid(e.target.checked));
        if (showAxes) showAxes.addEventListener('change', (e) => this.toggleAxes(e.target.checked));
        if (showBoundingBox) showBoundingBox.addEventListener('change', (e) => this.toggleBoundingBox(e.target.checked));
        
        // 光照控制
        const ambientIntensity = document.getElementById('ambientIntensity');
        const mainLightIntensity = document.getElementById('mainLightIntensity');
        
        if (ambientIntensity) {
            ambientIntensity.addEventListener('input', (e) => this.updateAmbientLight(e.target.value));
            ambientIntensity.addEventListener('change', (e) => this.updateValueDisplay('ambientValue', e.target.value));
        }
        
        if (mainLightIntensity) {
            mainLightIntensity.addEventListener('input', (e) => this.updateMainLight(e.target.value));
            mainLightIntensity.addEventListener('change', (e) => this.updateValueDisplay('mainLightValue', e.target.value));
        }
        
        // 变换控制
        ['scale', 'rotation', 'position'].forEach(transform => {
            ['X', 'Y', 'Z'].forEach(axis => {
                const input = document.getElementById(`${transform}${axis}`);
                if (input) {
                    input.addEventListener('input', (e) => this.updateTransform(transform, axis, e.target.value));
                }
            });
        });
        
        // 比例尺控制
        const showScaleBar = document.getElementById('showScaleBar');
        const scaleUnit = document.getElementById('scaleUnit');
        const scaleLength = document.getElementById('scaleLength');
        const scalePosition = document.getElementById('scalePosition');
        const scaleColor = document.getElementById('scaleColor');
        
        if (showScaleBar) showScaleBar.addEventListener('change', (e) => this.toggleScaleBar(e.target.checked));
        if (scaleUnit) scaleUnit.addEventListener('change', (e) => this.updateScaleUnit(e.target.value));
        if (scaleLength) {
            scaleLength.addEventListener('input', (e) => this.updateScaleLength(e.target.value));
            scaleLength.addEventListener('change', (e) => this.updateValueDisplay('scaleLengthValue', e.target.value));
        }
        if (scalePosition) scalePosition.addEventListener('change', (e) => this.updateScalePosition(e.target.value));
        if (scaleColor) scaleColor.addEventListener('change', (e) => this.updateScaleColor(e.target.value));
        
        // 文件选择器
        const fileInput = document.getElementById('fileInput');
        if (fileInput) fileInput.addEventListener('change', (e) => this.handleFileSelect(e));
        
        // 窗口事件
        window.addEventListener('resize', () => this.handleResize());
        window.addEventListener('beforeunload', () => this.cleanup());
    }
    
    /**
     * 初始化UI状态
     */
    initializeUI() {
        // 禁用保存和导出按钮
        this.setButtonState('saveModelBtn', false);
        this.setButtonState('exportModelBtn', false);
        
        // 设置默认值显示
        this.updateValueDisplay('ambientValue', '0.3');
        this.updateValueDisplay('mainLightValue', '1.0');
        
        // 设置默认变换值
        this.setTransformValues('scale', [1.0, 1.0, 1.0]);
        this.setTransformValues('rotation', [0, 0, 0]);
        this.setTransformValues('position', [0, 0, 0]);
        
        // 设置比例尺默认值
        this.scaleLength = 10.0; // 默认每格10米
        this.updateValueDisplay('scaleLengthValue', '10.0');
        
        // 更新状态
        this.updateStatus('就绪');
        this.updateModelStatus('未加载模型');
    }
    
    /**
     * 打开模型文件
     */
    async openModel() {
        try {
            const fileInput = document.getElementById('fileInput');
            if (fileInput) {
                fileInput.click();
            }
        } catch (error) {
            console.error('打开模型失败:', error);
            this.showError('打开模型失败: ' + error.message);
        }
    }
    
    /**
     * 处理文件选择
     */
    async handleFileSelect(event) {
        const file = event.target.files[0];
        if (!file) return;
        
        try {
            this.showLoading('正在加载模型...');
            this.updateStatus('加载中...');
            
            // 使用ModelViewer加载模型
            await this.modelViewer.loadModel(file);
            
            // 更新UI状态
            this.currentModel = file;
            this.setButtonState('saveModelBtn', true);
            this.setButtonState('exportModelBtn', true);
            
            // 更新模型信息
            this.updateModelInfo();
            this.updateModelStatus(`已加载: ${file.name}`);
            this.updateStatus('模型加载完成');
            
            // 适应视图
            this.fitToView();
            
            // 创建比例尺
            this.createScaleBar();
            
            // 针对大型模型优化相机设置
            this.optimizeCameraForLargeModel();
            
            console.log('模型加载成功:', file.name);
            
        } catch (error) {
            console.error('模型加载失败:', error);
            this.showError('模型加载失败: ' + error.message);
            this.updateStatus('加载失败');
        } finally {
            this.hideLoading();
        }
    }
    
    /**
     * 保存模型
     */
    async saveModel() {
        try {
            if (!this.currentModel) {
                this.showError('没有可保存的模型');
                return;
            }
            
            this.updateStatus('保存中...');
            // TODO: 实现模型保存逻辑
            this.updateStatus('保存完成');
            
        } catch (error) {
            console.error('保存模型失败:', error);
            this.showError('保存失败: ' + error.message);
            this.updateStatus('保存失败');
        }
    }
    
    /**
     * 导出模型
     */
    async exportModel() {
        try {
            if (!this.currentModel) {
                this.showError('没有可导出的模型');
                return;
            }
            
            this.updateStatus('导出中...');
            // TODO: 实现模型导出逻辑
            this.updateStatus('导出完成');
            
        } catch (error) {
            console.error('导出模型失败:', error);
            this.showError('导出失败: ' + error.message);
            this.updateStatus('导出失败');
        }
    }
    
    /**
     * 重置视图
     */
    resetView() {
        try {
            if (this.modelViewer) {
                this.modelViewer.resetCamera();
                this.updateStatus('视图已重置');
            }
        } catch (error) {
            console.error('重置视图失败:', error);
        }
    }
    
    /**
     * 适应视图 - 优化大型模型显示
     */
    fitToView() {
        try {
            if (this.modelViewer) {
                // 检查是否有模型加载
                if (this.currentModel) {
                    // 使用优化的适应视图方法
                    this.modelViewer.fitToView();
                    
                    // 对于大型模型，额外优化相机设置
                    this.optimizeCameraForLargeModel();
                } else {
                    // 没有模型时使用默认方法
                    this.modelViewer.fitToView();
                }
            }
            this.updateStatus('视图已适应');
        } catch (error) {
            console.error('适应视图失败:', error);
        }
    }
    
    /**
     * 针对大型模型优化相机设置
     */
    optimizeCameraForLargeModel() {
        try {
            if (!this.modelViewer || !this.modelViewer.scene) return;
            
            const scene = this.modelViewer.scene;
            const camera = scene.activeCamera;
            if (!camera) return;
            
            // 获取场景中所有网格的边界框
            let minX = Infinity, minY = Infinity, minZ = Infinity;
            let maxX = -Infinity, maxY = -Infinity, maxZ = -Infinity;
            
            scene.meshes.forEach(mesh => {
                if (mesh.isVisible && mesh !== scene.getMeshByName("axisX") && 
                    mesh !== scene.getMeshByName("axisY") && mesh !== scene.getMeshByName("axisZ")) {
                    const boundingInfo = mesh.getBoundingInfo();
                    if (boundingInfo) {
                        const min = boundingInfo.boundingBox.min;
                        const max = boundingInfo.boundingBox.max;
                        
                        minX = Math.min(minX, min.x);
                        minY = Math.min(minY, min.y);
                        minZ = Math.min(minZ, min.z);
                        maxX = Math.max(maxX, max.x);
                        maxY = Math.max(maxY, max.y);
                        maxZ = Math.max(maxZ, max.z);
                    }
                }
            });
            
            if (minX !== Infinity && maxX !== -Infinity) {
                const size = Math.max(maxX - minX, maxY - minY, maxZ - minZ);
                
                // 如果模型很大，调整相机设置
                if (size > 100) {
                    // 调整相机灵敏度
                    if (camera.panningSensibility) {
                        camera.panningSensibility = size * 2;
                    }
                    if (camera.angularSensibilityX) {
                        camera.angularSensibilityX = size * 5;
                    }
                    if (camera.angularSensibilityY) {
                        camera.angularSensibilityY = size * 5;
                    }
                    
                    console.log('大型模型相机优化完成，模型尺寸:', size);
                }
            }
        } catch (error) {
            console.warn('大型模型相机优化失败:', error);
        }
    }
    
    /**
     * 切换全屏
     */
    toggleFullscreen() {
        try {
            if (!document.fullscreenElement) {
                document.documentElement.requestFullscreen();
                this.updateStatus('已进入全屏模式');
            } else {
                document.exitFullscreen();
                this.updateStatus('已退出全屏模式');
            }
        } catch (error) {
            console.error('全屏切换失败:', error);
            this.showError('全屏切换失败');
        }
    }
    
    /**
     * 截图
     */
    takeScreenshot() {
        try {
            if (this.modelViewer && this.modelViewer.scene) {
                const canvas = this.modelViewer.scene.getEngine().getRenderingCanvas();
                const dataURL = canvas.toDataURL('image/png');
                
                // 创建下载链接
                const link = document.createElement('a');
                link.download = `screenshot_${Date.now()}.png`;
                link.href = dataURL;
                link.click();
                
                this.updateStatus('截图已保存');
            }
        } catch (error) {
            console.error('截图失败:', error);
            this.showError('截图失败');
        }
    }
    
    /**
     * 改变相机模式
     */
    changeCameraMode(mode) {
        try {
            if (this.modelViewer) {
                this.modelViewer.setCameraMode(mode);
                this.updateStatus(`相机模式: ${mode}`);
            }
        } catch (error) {
            console.error('改变相机模式失败:', error);
        }
    }
    
    /**
     * 设置渲染模式
     */
    setRenderMode(mode) {
        try {
            if (this.modelViewer) {
                this.modelViewer.setRenderMode(mode);
                
                // 更新按钮状态
                ['solidMode', 'wireframeMode', 'pointsMode'].forEach(btnId => {
                    const btn = document.getElementById(btnId);
                    if (btn) {
                        btn.classList.toggle('active', btnId === `${mode}Mode`);
                    }
                });
                
                this.updateStatus(`渲染模式: ${mode}`);
            }
        } catch (error) {
            console.error('设置渲染模式失败:', error);
        }
    }
    
    /**
     * 切换网格显示
     */
    toggleGrid(show) {
        try {
            if (this.modelViewer) {
                this.modelViewer.toggleGrid(show);
                this.updateStatus(`网格显示: ${show ? '开启' : '关闭'}`);
            }
        } catch (error) {
            console.error('切换网格失败:', error);
        }
    }
    
    /**
     * 切换坐标轴显示
     */
    toggleAxes(show) {
        try {
            if (this.modelViewer) {
                this.modelViewer.toggleAxes(show);
                this.updateStatus(`坐标轴显示: ${show ? '开启' : '关闭'}`);
            }
        } catch (error) {
            console.error('切换坐标轴失败:', error);
        }
    }
    
    /**
     * 切换边界框显示
     */
    toggleBoundingBox(show) {
        try {
            if (this.modelViewer) {
                this.modelViewer.toggleBoundingBox(show);
                this.updateStatus(`边界框显示: ${show ? '开启' : '关闭'}`);
            }
        } catch (error) {
            console.error('切换边界框失败:', error);
        }
    }
    
    /**
     * 更新环境光强度
     */
    updateAmbientLight(intensity) {
        try {
            if (this.modelViewer) {
                this.modelViewer.updateAmbientLight(parseFloat(intensity));
            }
        } catch (error) {
            console.error('更新环境光失败:', error);
        }
    }
    
    /**
     * 更新主光源强度
     */
    updateMainLight(intensity) {
        try {
            if (this.modelViewer) {
                this.modelViewer.updateMainLight(parseFloat(intensity));
            }
        } catch (error) {
            console.error('更新主光源失败:', error);
        }
    }
    
    /**
     * 更新模型名称
     */
    updateModelName(name) {
        try {
            if (this.modelViewer && this.currentModel) {
                // TODO: 实现模型重命名
                this.updateStatus(`模型名称: ${name}`);
            }
        } catch (error) {
            console.error('更新模型名称失败:', error);
        }
    }
    
    /**
     * 更新变换
     */
    updateTransform(type, axis, value) {
        try {
            if (this.modelViewer && this.currentModel) {
                const numValue = parseFloat(value) || 0;
                this.modelViewer.updateTransform(type, axis, numValue);
            }
        } catch (error) {
            console.error('更新变换失败:', error);
        }
    }
    
    /**
     * 设置变换值
     */
    setTransformValues(type, values) {
        ['X', 'Y', 'Z'].forEach((axis, index) => {
            const input = document.getElementById(`${type}${axis}`);
            if (input) {
                input.value = values[index];
            }
        });
    }
    
    /**
     * 更新模型信息
     */
    updateModelInfo() {
        try {
            if (this.modelViewer && this.currentModel) {
                const stats = this.modelViewer.getModelStats();
                if (stats) {
                    this.updateValueDisplay('polygonCount', stats.polygonCount || '-');
                    this.updateValueDisplay('vertexCount', stats.vertexCount || '-');
                    this.updateValueDisplay('materialCount', stats.materialCount || '-');
                }
            }
        } catch (error) {
            console.error('更新模型信息失败:', error);
        }
    }
    
    /**
     * 更新值显示
     */
    updateValueDisplay(elementId, value) {
        const element = document.getElementById(elementId);
        if (element) {
            element.textContent = value;
        }
    }
    
    /**
     * 设置按钮状态
     */
    setButtonState(buttonId, enabled) {
        const button = document.getElementById(buttonId);
        if (button) {
            button.disabled = !enabled;
        }
    }
    
    /**
     * 更新状态
     */
    updateStatus(text) {
        const statusElement = document.getElementById('statusText');
        if (statusElement) {
            statusElement.textContent = text;
        }
    }
    
    /**
     * 更新模型状态
     */
    updateModelStatus(text) {
        const statusElement = document.getElementById('modelStatus');
        if (statusElement) {
            statusElement.textContent = text;
        }
    }
    
    /**
     * 显示加载状态
     */
    showLoading(text) {
        const overlay = document.getElementById('loadingOverlay');
        const textElement = document.getElementById('loadingText');
        
        if (overlay) {
            overlay.classList.add('show');
            // 强制重排以确保过渡动画正常工作
            overlay.offsetHeight;
        }
        if (textElement) textElement.textContent = text;
    }
    
    /**
     * 隐藏加载状态
     */
    hideLoading() {
        const overlay = document.getElementById('loadingOverlay');
        if (overlay) {
            overlay.classList.remove('show');
        }
    }
    
    /**
     * 显示错误信息
     */
    showError(message) {
        console.error(message);
        this.updateStatus(`错误: ${message}`);
        
        // 可以添加一个错误提示UI
        setTimeout(() => {
            this.updateStatus('就绪');
        }, 3000);
    }
    
    /**
     * 启动性能监控
     */
    startPerformanceMonitoring() {
        this.lastTime = performance.now();
        this.updatePerformance();
    }
    
    /**
     * 更新性能信息
     */
    updatePerformance() {
        const currentTime = performance.now();
        const deltaTime = currentTime - this.lastTime;
        
        if (deltaTime > 0) {
            this.fpsCounter = Math.round(1000 / deltaTime);
        }
        
        // 更新FPS显示
        const fpsElement = document.getElementById('fpsCounter');
        if (fpsElement) {
            // 确保FPS显示格式一致，避免宽度变化
            fpsElement.textContent = this.fpsCounter.toString().padStart(2, ' ');
        }
        
        // 更新内存使用（如果可用）
        if (performance.memory) {
            const memoryElement = document.getElementById('memoryUsage');
            if (memoryElement) {
                const memoryMB = Math.round(performance.memory.usedJSHeapSize / 1024 / 1024);
                // 确保内存显示格式一致
                memoryElement.textContent = `${memoryMB.toString().padStart(3, ' ')}MB`;
            }
        }
        
        this.lastTime = currentTime;
        requestAnimationFrame(() => this.updatePerformance());
    }
    
    /**
     * 处理窗口大小变化
     */
    handleResize() {
        try {
            if (this.modelViewer && this.modelViewer.engine) {
                // 使用正确的Babylon.js resize方法
                this.modelViewer.engine.resize();
            }
        } catch (error) {
            console.error('处理窗口大小变化失败:', error);
        }
    }
    
    /**
     * 清理资源
     */
    cleanup() {
        try {
            if (this.modelViewer) {
                this.modelViewer.dispose();
            }
            // 清理比例尺
            this.removeScaleBar();
            console.log('3D模型编辑器已清理');
        } catch (error) {
            console.error('清理失败:', error);
        }
    }
    
    /**
     * 创建智能比例尺 - 与网格系统同步
     */
    createScaleBar(updateGrid = true) {
        try {
            if (!this.modelViewer || !this.modelViewer.scene || !this.scaleBarEnabled) {
                return;
            }
            
            this.removeScaleBar();
            
            const scene = this.modelViewer.scene;
            const gridSize = this.scaleLength; // 使用比例尺长度作为网格大小
            const scaleBarColor = BABYLON.Color3.FromHexString(this.scaleColor);
            
            // 获取网格每格实际显示的大小
            const actualGridSize = this.modelViewer.getGridDisplaySize ? 
                this.modelViewer.getGridDisplaySize(gridSize) : gridSize;
            
            // 创建比例尺线条 - 显示一个网格的大小
            const scaleBarPoints = [
                new BABYLON.Vector3(0, 0, 0),
                new BABYLON.Vector3(actualGridSize, 0, 0)
            ];
            
            // 添加网格刻度标记
            const tickMarks = [];
            for (let i = 0; i <= 5; i++) {
                const x = (actualGridSize / 5) * i;
                tickMarks.push(
                    new BABYLON.Vector3(x, 0, 0),
                    new BABYLON.Vector3(x, 0, 0.1)
                );
            }
            
            // 合并主线条和刻度标记
            const allPoints = [...scaleBarPoints, ...tickMarks];
            
            this.scaleBar = BABYLON.MeshBuilder.CreateLines("scaleBar", {
                points: allPoints,
                updatable: true
            }, scene);
            
            // 设置比例尺材质
            const scaleBarMaterial = new BABYLON.StandardMaterial("scaleBarMaterial", scene);
            scaleBarMaterial.emissiveColor = scaleBarColor;
            scaleBarMaterial.disableLighting = true;
            this.scaleBar.material = scaleBarMaterial;
            
            // 设置比例尺位置
            this.updateScaleBarPosition();
            
            // 添加比例尺标签
            this.createScaleBarLabel();
            
            // 只有在需要时才更新网格大小，避免递归调用
            if (updateGrid) {
                this.updateGridSize(gridSize);
            }
            
            console.log('智能比例尺创建成功:', {
                比例尺长度: gridSize + '米',
                每格实际显示: actualGridSize + '米',
                网格大小: gridSize + '米'
            });
            
        } catch (error) {
            console.error('创建比例尺失败:', error);
        }
    }
    
    /**
     * 创建智能比例尺标签 - 显示准确的网格信息
     */
    createScaleBarLabel() {
        try {
            if (!this.modelViewer || !this.modelViewer.scene || !this.scaleBar) {
                return;
            }
            
            const scene = this.modelViewer.scene;
            
            // 创建更准确的标签文本，反映网格精度
            let labelText;
            const unitText = this.getScaleUnitText();
            
            if (this.scaleLength >= 10) {
                labelText = `网格精度: ${this.scaleLength}${unitText}/格`;
            } else if (this.scaleLength >= 1) {
                labelText = `网格精度: ${this.scaleLength}${unitText}/格`;
            } else if (this.scaleLength >= 0.1) {
                labelText = `网格精度: ${this.scaleLength}${unitText}/格`;
            } else if (this.scaleLength >= 0.01) {
                labelText = `网格精度: ${this.scaleLength}${unitText}/格`;
            } else {
                labelText = `网格精度: ${this.scaleLength}${unitText}/格`;
            }
            
            // 如果有模型，显示模型占用格子数
            if (this.modelViewer && this.modelViewer.model) {
                const modelInfo = this.modelViewer.getModelInfo();
                if (modelInfo) {
                    const { size } = modelInfo;
                    // 关键修复：使用转换后的米值计算模型占用格子数
                    const gridSizeInMeters = this.getGridSizeInMeters();
                    const gridX = Math.ceil(size.x / gridSizeInMeters);
                    const gridY = Math.ceil(size.y / gridSizeInMeters);
                    labelText += ` | 模型占用: ${gridX}×${gridY}格`;
                }
            }
            
            // 创建文本标签
            const label = new BABYLON.GUI.TextBlock();
            label.text = labelText;
            label.color = this.scaleColor;
            label.fontSize = 14;
            label.fontFamily = "Arial";
            
            // 创建GUI容器
            const advancedTexture = BABYLON.GUI.AdvancedDynamicTexture.CreateFullscreenUI("scaleBarUI", true, scene);
            this.scaleBarUI = advancedTexture; // 保存引用
            
            const container = new BABYLON.GUI.Rectangle();
            container.width = "350px"; // 增加宽度以容纳更多信息
            container.height = "30px";
            container.cornerRadius = 5;
            container.background = "rgba(0, 0, 0, 0.7)";
            container.addControl(label);
            
            // 设置标签位置
            this.updateScaleBarLabelPosition(container);
            
            advancedTexture.addControl(container);
            
        } catch (error) {
            console.error('创建比例尺标签失败:', error);
        }
    }
    
    /**
     * 更新比例尺位置
     */
    updateScaleBarPosition() {
        try {
            if (!this.scaleBar || !this.modelViewer || !this.modelViewer.scene) {
                return;
            }
            
            const scene = this.modelViewer.scene;
            const camera = scene.activeCamera;
            if (!camera) return;
            
            // 根据位置设置计算比例尺的世界坐标位置
            const position = this.calculateScaleBarWorldPosition();
            this.scaleBar.position = position;
            
            // 确保比例尺始终面向相机
            this.scaleBar.lookAt(camera.position);
            
        } catch (error) {
            console.error('更新比例尺位置失败:', error);
        }
    }
    
    /**
     * 计算比例尺的世界坐标位置
     */
    calculateScaleBarWorldPosition() {
        try {
            if (!this.modelViewer || !this.modelViewer.scene) {
                return BABYLON.Vector3.Zero();
            }
            
            const scene = this.modelViewer.scene;
            const camera = scene.activeCamera;
            if (!camera) return BABYLON.Vector3.Zero();
            
            // 获取相机视图矩阵
            const viewMatrix = camera.getViewMatrix();
            const projectionMatrix = camera.getProjectionMatrix();
            
            // 根据屏幕位置计算世界坐标
            let screenX, screenY;
            
            switch (this.scalePosition) {
                case 'bottom-left':
                    screenX = -0.8;
                    screenY = -0.8;
                    break;
                case 'bottom-right':
                    screenX = 0.8;
                    screenY = -0.8;
                    break;
                case 'top-left':
                    screenX = -0.8;
                    screenY = 0.8;
                    break;
                case 'top-right':
                    screenX = 0.8;
                    screenY = 0.8;
                    break;
                default:
                    screenX = -0.8;
                    screenY = -0.8;
            }
            
            // 将屏幕坐标转换为世界坐标
            const worldPos = BABYLON.Vector3.Unproject(
                new BABYLON.Vector3(screenX, screenY, 0),
                scene.getEngine().getRenderWidth(),
                scene.getEngine().getRenderHeight(),
                BABYLON.Matrix.Identity(),
                viewMatrix,
                projectionMatrix
            );
            
            return worldPos;
            
        } catch (error) {
            console.error('计算比例尺位置失败:', error);
            return BABYLON.Vector3.Zero();
        }
    }
    
    /**
     * 更新比例尺标签位置
     */
    updateScaleBarLabelPosition(container) {
        try {
            if (!container) return;
            
            switch (this.scalePosition) {
                case 'bottom-left':
                    container.horizontalAlignment = BABYLON.GUI.Control.HORIZONTAL_ALIGNMENT_LEFT;
                    container.verticalAlignment = BABYLON.GUI.Control.VERTICAL_ALIGNMENT_BOTTOM;
                    break;
                case 'bottom-right':
                    container.horizontalAlignment = BABYLON.GUI.Control.HORIZONTAL_ALIGNMENT_RIGHT;
                    container.verticalAlignment = BABYLON.GUI.Control.VERTICAL_ALIGNMENT_BOTTOM;
                    break;
                case 'top-left':
                    container.horizontalAlignment = BABYLON.GUI.Control.HORIZONTAL_ALIGNMENT_LEFT;
                    container.verticalAlignment = BABYLON.GUI.Control.VERTICAL_ALIGNMENT_TOP;
                    break;
                case 'top-right':
                    container.horizontalAlignment = BABYLON.GUI.Control.HORIZONTAL_ALIGNMENT_RIGHT;
                    container.verticalAlignment = BABYLON.GUI.Control.VERTICAL_ALIGNMENT_TOP;
                    break;
            }
            
        } catch (error) {
            console.error('更新比例尺标签位置失败:', error);
        }
    }
    
    /**
     * 移除比例尺
     */
    removeScaleBar() {
        try {
            if (this.scaleBar) {
                this.scaleBar.dispose();
                this.scaleBar = null;
            }
            
            // 移除GUI元素 - 使用保存的引用
            if (this.scaleBarUI) {
                try {
                    this.scaleBarUI.dispose();
                    this.scaleBarUI = null;
                } catch (uiError) {
                    console.warn('移除比例尺UI元素时出错:', uiError);
                }
            }
            
        } catch (error) {
            console.error('移除比例尺失败:', error);
        }
    }
    
    /**
     * 切换比例尺显示
     */
    toggleScaleBar(show) {
        try {
            this.scaleBarEnabled = show;
            
            if (show) {
                this.createScaleBar();
            } else {
                this.removeScaleBar();
            }
            
            this.updateStatus(`比例尺显示: ${show ? '开启' : '关闭'}`);
            
        } catch (error) {
            console.error('切换比例尺失败:', error);
        }
    }
    
    /**
     * 更新比例尺单位
     */
    updateScaleUnit(unit) {
        try {
            this.scaleUnit = unit;
            
            // 关键修复：单位改变时，使用转换后的米值更新网格
            const gridSizeInMeters = this.getGridSizeInMeters();
            this.updateGridSize(gridSizeInMeters);
            
            if (this.scaleBarEnabled) {
                this.createScaleBar();
            }
            
            // 更新网格覆盖范围信息
            this.updateGridCoverageInfo();
            
            this.updateStatus(`比例尺单位: ${this.getScaleUnitText()} (网格精度: ${this.scaleLength} ${this.getScaleUnitText()} = ${gridSizeInMeters.toFixed(3)}米/格)`);
            
        } catch (error) {
            console.error('更新比例尺单位失败:', error);
        }
    }
    
    /**
     * 更新网格精度（每格大小）
     */
    updateScaleLength(length) {
        try {
            this.scaleLength = parseFloat(length);
            
            // 关键修复：将UI值转换为米后再传递给3D引擎
            const gridSizeInMeters = this.getGridSizeInMeters();
            this.updateGridSize(gridSizeInMeters);
            
            if (this.scaleBarEnabled) {
                this.createScaleBar();
            }
            
            // 更新网格覆盖范围信息
            this.updateGridCoverageInfo();
            
            // 更新状态显示
            this.updateStatus(`网格精度: ${this.scaleLength} ${this.getScaleUnitText()} (实际: ${gridSizeInMeters.toFixed(3)}米/格)`);
            
        } catch (error) {
            console.error('更新网格精度失败:', error);
        }
    }
    
    /**
     * 更新比例尺位置
     */
    updateScalePosition(position) {
        try {
            this.scalePosition = position;
            
            if (this.scaleBarEnabled) {
                this.createScaleBar();
            }
            
            this.updateStatus(`比例尺位置: ${position}`);
            
        } catch (error) {
            console.error('更新比例尺位置失败:', error);
        }
    }
    
    /**
     * 更新比例尺颜色
     */
    updateScaleColor(color) {
        try {
            this.scaleColor = color;
            
            if (this.scaleBarEnabled) {
                this.createScaleBar();
            }
            
        } catch (error) {
            console.error('更新比例尺颜色失败:', error);
        }
    }
    
    /**
     * 获取比例尺单位文本
     */
    getScaleUnitText() {
        const unitMap = {
            'm': '米',
            'cm': '厘米',
            'mm': '毫米',
            'ft': '英尺',
            'in': '英寸'
        };
        return unitMap[this.scaleUnit] || '米';
    }
    
    /**
     * 将UI的网格精度值转换为米
     * 这是关键方法：确保UI显示的单位正确转换为3D引擎使用的米
     */
    getGridSizeInMeters() {
        const value = this.scaleLength;
        const unit = this.scaleUnit;
        
        switch (unit) {
            case 'm':
                return value;
            case 'cm':
                return value / 100;
            case 'mm':
                return value / 1000;
            case 'ft':
                return value * 0.3048;
            case 'in':
                return value * 0.0254;
            default:
                return value; // 默认按米处理
        }
    }
    
    /**
     * 更新网格大小
     */
    updateGridSize(gridSize) {
        try {
            if (!this.modelViewer || !this.modelViewer.scene || this.isUpdatingGrid) {
                return;
            }
            
            this.isUpdatingGrid = true;
            
            // 更新ModelViewer中的网格大小
            if (this.modelViewer.updateGridSize) {
                this.modelViewer.updateGridSize(gridSize);
            }
            
            // 更新内部网格大小记录
            this.gridSize = gridSize;
            
            // 更新比例尺显示 - 但不调用updateGridSize避免递归
            if (this.scaleBarEnabled) {
                this.createScaleBar(false); // 传递false表示不更新网格
            }
            
            console.log('网格大小已更新为:', gridSize);
            
        } catch (error) {
            console.error('更新网格大小失败:', error);
        } finally {
            this.isUpdatingGrid = false;
        }
    }
    
    /**
     * 更新网格覆盖范围信息
     */
    updateGridCoverageInfo() {
        try {
            // 关键修复：使用转换后的米值进行计算，但显示用户选择的单位
            const gridSizeInMeters = this.getGridSizeInMeters();
            const unitText = this.getScaleUnitText();
            
            // 计算网格覆盖范围（基于model-viewer.js的逻辑，使用米值）
            let totalSize, subdivisions;
            
            if (gridSizeInMeters >= 100) {
                totalSize = Math.max(300, gridSizeInMeters * 3);
                subdivisions = Math.max(15, Math.floor(totalSize / gridSizeInMeters));
            } else if (gridSizeInMeters >= 10) {
                totalSize = Math.max(50, gridSizeInMeters * 3);
                subdivisions = Math.max(15, Math.floor(totalSize / gridSizeInMeters));
            } else if (gridSizeInMeters >= 1) {
                totalSize = Math.max(20, gridSizeInMeters * 5);
                subdivisions = Math.max(20, Math.floor(totalSize / gridSizeInMeters));
            } else if (gridSizeInMeters >= 0.1) {
                totalSize = Math.max(10, gridSizeInMeters * 10);
                subdivisions = Math.max(20, Math.floor(totalSize / gridSizeInMeters));
            } else if (gridSizeInMeters >= 0.01) {
                totalSize = Math.max(5, gridSizeInMeters * 20);
                subdivisions = Math.max(25, Math.floor(totalSize / gridSizeInMeters));
            } else {
                totalSize = Math.max(2, gridSizeInMeters * 50);
                subdivisions = Math.max(30, Math.floor(totalSize / gridSizeInMeters));
            }
            
            const coverageArea = totalSize * totalSize;
            const totalGrids = subdivisions * subdivisions;
            
            // 更新界面显示 - 显示用户选择的单位，但计算基于米值
            const gridCoverageInfo = document.getElementById('gridCoverageInfo');
            if (gridCoverageInfo) {
                gridCoverageInfo.innerHTML = `
                    <strong>覆盖范围:</strong> ${totalSize.toFixed(2)}×${totalSize.toFixed(2)} ${unitText}<br>
                    <strong>网格数量:</strong> ${subdivisions}×${subdivisions} = ${totalGrids}格<br>
                    <strong>覆盖面积:</strong> ${coverageArea.toFixed(2)} ${unitText}²<br>
                    <strong>精度说明:</strong> 每格代表${this.scaleLength} ${unitText} (实际: ${gridSizeInMeters.toFixed(3)}米/格)
                `;
            }
            
            // 如果有模型，计算模型占用格子数
            if (this.modelViewer && this.modelViewer.model) {
                this.updateModelGridInfo();
            }
            
        } catch (error) {
            console.error('更新网格覆盖范围信息失败:', error);
        }
    }
    
    /**
     * 更新模型网格信息
     */
    updateModelGridInfo() {
        try {
            if (!this.modelViewer || !this.modelViewer.model) return;
            
            const modelInfo = this.modelViewer.getModelInfo();
            if (!modelInfo) return;
            
            // 关键修复：使用转换后的米值进行计算
            const gridSizeInMeters = this.getGridSizeInMeters();
            const { size } = modelInfo;
            
            // 计算模型占用格子数（基于米值）
            const gridX = Math.ceil(size.x / gridSizeInMeters);
            const gridY = Math.ceil(size.y / gridSizeInMeters);
            const gridZ = Math.ceil(size.z / gridSizeInMeters);
            
            console.log('模型网格占用信息:', {
                模型尺寸: `${size.x.toFixed(2)}×${size.y.toFixed(2)}×${size.z.toFixed(2)}米`,
                网格精度: `${this.scaleLength} ${this.getScaleUnitText()} (实际: ${gridSizeInMeters.toFixed(3)}米/格)`,
                占用格子数: `${gridX}×${gridY}×${gridZ}格`,
                说明: `小网格=高精度，模型占用更多格子；大网格=低精度，模型占用更少格子`
            });
            
        } catch (error) {
            console.error('更新模型网格信息失败:', error);
        }
    }
}

// 页面加载完成后初始化
document.addEventListener('DOMContentLoaded', () => {
    try {
        window.modelEditor = new ModelEditor();
    } catch (error) {
        console.error('初始化3D模型编辑器失败:', error);
    }
});
