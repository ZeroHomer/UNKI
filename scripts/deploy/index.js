const shell = require('shelljs');
const path = require('path');

// 部署主函数
async function deploy() {
  console.log('开始部署项目到阿里云 Serverless...');

  try {
    // 部署后端API
    console.log('部署后端API服务...');
    shell.cd(path.join(__dirname, '../../apps/api'));
    shell.exec('GOOS=linux GOARCH=amd64 go build -o main .');
    
    // 检查构建是否成功
    if (shell.test('-f', 'main')) {
      console.log('后端API构建成功');
    } else {
      console.error('后端API构建失败');
      process.exit(1);
    }

    // 部署前端Web应用
    console.log('部署前端Web应用...');
    shell.cd(path.join(__dirname, '../../apps/web'));
    shell.exec('npm install');
    shell.exec('npm run build');
    
    // 检查构建是否成功
    if (shell.test('-d', 'dist')) {
      console.log('前端Web应用构建成功');
    } else {
      console.error('前端Web应用构建失败');
      process.exit(1);
    }

    // 部署小程序
    console.log('部署小程序...');
    shell.cd(path.join(__dirname, '../../apps/miniprogram'));
    shell.exec('npm install');
    shell.exec('npm run build:weapp');
    
    // 检查构建是否成功
    if (shell.test('-d', 'dist')) {
      console.log('小程序构建成功');
    } else {
      console.error('小程序构建失败');
      process.exit(1);
    }

    console.log('项目部署完成！');
    
  } catch (error) {
    console.error('部署过程中出现错误:', error);
    process.exit(1);
  }
}

// 执行部署
deploy();