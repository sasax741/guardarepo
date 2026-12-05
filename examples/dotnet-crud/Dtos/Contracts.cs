using System.ComponentModel.DataAnnotations;

namespace DotnetCrud.Dtos;

public record CreateUserRequest(
    [Required, EmailAddress] string Email,
    [Required] string Name);

public record UserResponse(int Id, string Email, string Name);
