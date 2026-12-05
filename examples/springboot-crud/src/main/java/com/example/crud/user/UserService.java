package com.example.crud.user;

import com.example.crud.common.NotFoundException;
import com.example.crud.user.dto.CreateUserRequest;
import com.example.crud.user.dto.UserResponse;
import java.util.List;
import org.springframework.stereotype.Service;

@Service
public class UserService {

    private final UserRepository repository;

    public UserService(UserRepository repository) {
        this.repository = repository;
    }

    public List<UserResponse> findAll() {
        return repository.findAll().stream().map(UserResponse::from).toList();
    }

    public UserResponse findById(Long id) {
        return repository.findById(id)
                .map(UserResponse::from)
                .orElseThrow(() -> new NotFoundException("user " + id + " not found"));
    }

    public UserResponse create(CreateUserRequest request) {
        User user = new User(request.email(), request.name());
        return UserResponse.from(repository.save(user));
    }

    public void delete(Long id) {
        if (!repository.existsById(id)) {
            throw new NotFoundException("user " + id + " not found");
        }
        repository.deleteById(id);
    }
}
