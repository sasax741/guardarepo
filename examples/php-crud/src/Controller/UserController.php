<?php

declare(strict_types=1);

namespace App\Controller;

use App\Model\User;
use App\Service\UserService;
use InvalidArgumentException;

final class UserController
{
    public function __construct(private readonly UserService $service)
    {
    }

    public function list(): void
    {
        $this->json(array_map(static fn (User $user): array => $user->toArray(), $this->service->list()));
    }

    public function get(int $id): void
    {
        $user = $this->service->get($id);
        if ($user === null) {
            $this->json(['error' => 'not found'], 404);
            return;
        }
        $this->json($user->toArray());
    }

    public function create(): void
    {
        $input = json_decode((string) file_get_contents('php://input'), true, 512, JSON_THROW_ON_ERROR);
        try {
            $user = $this->service->create(is_array($input) ? $input : []);
        } catch (InvalidArgumentException $exception) {
            $this->json(['error' => $exception->getMessage()], 422);
            return;
        }
        $this->json($user->toArray(), 201);
    }

    public function delete(int $id): void
    {
        if (!$this->service->delete($id)) {
            $this->json(['error' => 'not found'], 404);
            return;
        }
        http_response_code(204);
    }

    private function json(mixed $data, int $status = 200): void
    {
        http_response_code($status);
        header('Content-Type: application/json');
        echo json_encode($data, JSON_THROW_ON_ERROR);
    }
}
