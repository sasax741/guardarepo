using System.ComponentModel.DataAnnotations;

namespace DotnetCrud.Dtos;

public record CreateUserRequest(
    [property: Required, EmailAddress] string Email,
    [property: Required] string Name);

public record UserResponse(int Id, string Email, string Name);
