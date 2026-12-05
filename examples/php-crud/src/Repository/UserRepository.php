<?php

declare(strict_types=1);

namespace App\Repository;

use App\Model\User;
use PDO;

final class UserRepository
{
    public function __construct(private readonly PDO $pdo)
    {
    }

    /** @return list<User> */
    public function findAll(): array
    {
        $rows = $this->pdo->query('SELECT id, email, name FROM users ORDER BY id')->fetchAll();

        return array_map(static fn (array $row): User => User::fromRow($row), $rows);
    }

    public function findById(int $id): ?User
    {
        $statement = $this->pdo->prepare('SELECT id, email, name FROM users WHERE id = :id');
        $statement->execute(['id' => $id]);
        $row = $statement->fetch();

        return $row === false ? null : User::fromRow($row);
    }

    public function create(string $email, string $name): User
    {
        $statement = $this->pdo->prepare('INSERT INTO users (email, name) VALUES (:email, :name)');
        $statement->execute(['email' => $email, 'name' => $name]);

        return new User((int) $this->pdo->lastInsertId(), $email, $name);
    }

    public function delete(int $id): bool
    {
        $statement = $this->pdo->prepare('DELETE FROM users WHERE id = :id');
        $statement->execute(['id' => $id]);

        return $statement->rowCount() > 0;
    }
}
