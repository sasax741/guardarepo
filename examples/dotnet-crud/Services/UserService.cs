using DotnetCrud.Data;
using DotnetCrud.Dtos;
using DotnetCrud.Models;
using Microsoft.EntityFrameworkCore;

namespace DotnetCrud.Services;

public class UserService
{
    private readonly AppDbContext _db;

    public UserService(AppDbContext db) => _db = db;

    public async Task<List<UserResponse>> FindAllAsync(CancellationToken ct = default) =>
        await _db.Users
            .Select(u => new UserResponse(u.Id, u.Email, u.Name))
            .ToListAsync(ct);

    public async Task<UserResponse?> FindByIdAsync(int id, CancellationToken ct = default) =>
        await _db.Users
            .Where(u => u.Id == id)
            .Select(u => new UserResponse(u.Id, u.Email, u.Name))
            .FirstOrDefaultAsync(ct);

    public async Task<UserResponse> CreateAsync(CreateUserRequest request, CancellationToken ct = default)
    {
        var user = new User { Email = request.Email, Name = request.Name };
        _db.Users.Add(user);
        await _db.SaveChangesAsync(ct);
        return new UserResponse(user.Id, user.Email, user.Name);
    }

    public async Task<bool> DeleteAsync(int id, CancellationToken ct = default)
    {
        var user = await _db.Users.FindAsync(new object[] { id }, ct);
        if (user is null)
        {
            return false;
        }

        _db.Users.Remove(user);
        await _db.SaveChangesAsync(ct);
        return true;
    }
}
