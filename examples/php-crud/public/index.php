<?php

declare(strict_types=1);

use App\Controller\UserController;
use App\Repository\UserRepository;
use App\Service\UserService;
use App\Support\Database;

spl_autoload_register(static function (string $class): void {
    $prefix = 'App\\';
    if (!str_starts_with($class, $prefix)) {
        return;
    }
    $path = dirname(__DIR__) . '/src/' . str_replace('\\', '/', substr($class, strlen($prefix))) . '.php';
    if (is_file($path)) {
        require $path;
    }
});

$controller = new UserController(new UserService(new UserRepository(Database::connect())));

$method = $_SERVER['REQUEST_METHOD'] ?? 'GET';
$path = parse_url($_SERVER['REQUEST_URI'] ?? '/', PHP_URL_PATH) ?: '/';

if ($method === 'GET' && $path === '/api/users') {
    $controller->list();
    return;
}

if ($method === 'POST' && $path === '/api/users') {
    $controller->create();
    return;
}

if (preg_match('#^/api/users/(\d+)$#', $path, $matches) === 1) {
    if ($method === 'GET') {
        $controller->get((int) $matches[1]);
        return;
    }
    if ($method === 'DELETE') {
        $controller->delete((int) $matches[1]);
        return;
    }
}

http_response_code(404);
header('Content-Type: application/json');
echo json_encode(['error' => 'not found'], JSON_THROW_ON_ERROR);
