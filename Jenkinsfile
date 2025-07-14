pipeline {
  agent any

  environment {
    PATH = "$HOME/.local/bin:$PATH"
    ANSIBLE_ROLES_PATH = "ansible/roles"
    ANSIBLE_SSH_CONTROL_PATH_DIR = "/tmp/.ansible-${env.USER}"
  }

  stages {
    stage('Checkout') {
      steps {
        git credentialsId: 'Gitea-token', url: 'https://gitea.kood.tech/leonardonino/infrastructure-insight.git', branch: 'main'
      }
    }

    stage('Configure permissions') {
      steps {
        sh 'chmod 600 ansible/keys/shared-vagrant-key'
        sh 'ssh-keygen -R "[172.23.48.1]:2220" || true'
      }
    }

    stage('Install Ansible collection') {
      steps {
        sh 'ansible-galaxy collection install community.docker --force'
      }
    }

    stage('Run Ansible Playbook for appserver') {
      steps {
        sh 'ansible-playbook -i ansible/inventories/vms/hosts.ini ansible/playbooks/setup.yml -l appserver'
      }
    }
  }

  post {
    success {
      script {
        withCredentials([string(credentialsId: 'discord-webhook-url', variable: 'WEBHOOK')]) {
          sh """
          curl -X POST -H 'Content-Type: application/json' \
          -d '{ "content": ":rocket: Deploy SUCCESS on appserver. Pipeline name: ${env.JOB_NAME}  .Build number: ${env.BUILD_NUMBER} .Branch name: ${env.GIT_BRANCH} .SHA commit: ${env.GIT_COMMIT}" }' \
          "$WEBHOOK"
          """
        }
      }
    }
    failure {
      script {
        withCredentials([string(credentialsId: 'discord-webhook-url', variable: 'WEBHOOK')]) {
          sh """
          curl -X POST -H 'Content-Type: application/json' \
          -d '{ "content": ":x: Deploy FAILED on appserver. Pipeline name: ${env.JOB_NAME}.Build number: ${env.BUILD_NUMBER} .Branch name: ${env.GIT_BRANCH} .SHA commit: ${env.GIT_COMMIT}" }' \
          "$WEBHOOK"
          """
        }
      }
    }
  }
}
