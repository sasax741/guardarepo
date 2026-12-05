using DotnetCrud.Models;
using Microsoft.EntityFrameworkCore;

namespace DotnetCrud.Data;

public class AppDbContext : DbContext
{
    public AppDbContext(DbContextOptions<AppDbContext> options) : base(options)
    {
    }

    public DbSet<User> Users => Set<User>();
}
