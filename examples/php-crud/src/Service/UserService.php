<?php

declare(strict_types=1);

namespace App\Service;

use App\Model\User;
use App\Repository\UserRepository;
use InvalidArgumentException;

final class UserService
{
    public function __construct(private readonly UserRepository $repository)
    {
    }

    /** @return list<User> */
    public function list(): array
    {
        return $this->repository->findAll();
    }

    public function get(int $id): ?User
    {
        return $this->repository->findById($id);
    }

    public function create(array $input): User
    {
        $email = trim((string) ($input['email'] ?? ''));
        $name = trim((string) ($input['name'] ?? ''));

        if (filter_var($email, FILTER_VALIDATE_EMAIL) === false) {
            throw new InvalidArgumentException('invalid email');
        }
        if ($name === '') {
            throw new InvalidArgumentException('name is required');
        }

        return $this->repository->create($email, $name);
    }

    public function delete(int $id): bool
    {
        return $this->repository->delete($id);
    }
}
