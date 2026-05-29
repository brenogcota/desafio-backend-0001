#### desafio-backend-0001

## Servidor HTTP simples

Você foi contratado para desenvolver um sistema para uma biblioteca

### Requisitos Funcionais
1. Gerenciamento do Acervo

Listar todos os livros disponíveis com título, autor, ISBN e quantidade de cópias disponíveis
Adicionar novos livros ao acervo (com suporte a múltiplas cópias do mesmo título)
Atualizar a quantidade de cópias de um título já cadastrado

2. Empréstimos

Registrar o empréstimo de um livro para um aluno (identificado por nome ou matrícula)
Ao realizar o empréstimo, decrementar a quantidade de cópias disponíveis do título
Impedir o empréstimo se não houver cópias disponíveis
Cada empréstimo deve registrar a data de retirada e a data limite de devolução (20 dias corridos)

3. Devoluções e Renovações

Registrar a devolução de um livro, incrementando as cópias disponíveis novamente
Permitir a renovação do empréstimo, estendendo o prazo por mais 20 dias a partir da data atual
Verificar se um empréstimo específico está em atraso (data atual > data limite)
Listar todos os empréstimos em atraso


### Regras de Negócio

- Um livro só pode ser emprestado se copias_disponiveis > 0
- A data limite é sempre data_retirada + 20 dias
- Não é possível devolver ou renovar um empréstimo já marcado como devolvido
- Um empréstimo está em atraso se data_atual > data_limite e devolvido == false

### Critérios de Avaliação

- Modelagem dos dados
- Validações e tratamento de erros adequados
- Clareza das respostas da API (status HTTP corretos, rotas e uso correto dos métodos get, post, put, delete)
- A persistência dos dados pode ser feita em memória
- Usar uma linguagem de programação de sua preferência (python, golang, java). Só não pode ser em node
