local localAppData = os.getenv("LOCALAPPDATA")
local outputDir = localAppData .. "\\TLC_MapBridge"
local tmpFile = outputDir .. "\\live_coords.tmp"
local targetFile = outputDir .. "\\live_coords.json"

-- Sicherstellen, dass der Zielordner existiert
os.execute('mkdir "' .. outputDir .. '" >nul 2>&1')

print("[TLC_CoordExporter] Gestartet. Ziel: " .. targetFile .. "\n")

local function WriteAtomicJson(jsonStr)
    local file = io.open(tmpFile, "w")
    if not file then return end
    file:write(jsonStr)
    file:close()
    os.remove(targetFile)
    os.rename(tmpFile, targetFile)
end

LoopAsync(500, function()
    local pc = FindFirstOf("PlayerController")
    local inWorld = false
    local x, y, z, yaw = 0.0, 0.0, 0.0, 0.0

    if pc and pc:IsValid() then
        local pawn = pc.Pawn
        if pawn and pawn:IsValid() then
            local loc = pawn:K2_GetActorLocation()
            local rot = pc:GetControlRotation()
            if loc then
                x = loc.X or 0.0
                y = loc.Y or 0.0
                z = loc.Z or 0.0
                inWorld = true
            end
            if rot then
                yaw = rot.Yaw or 0.0
            end
        end
    end

    local json = string.format(
        '{\n  "version": 1,\n  "inWorld": %s,\n  "timestamp": %d,\n  "player": {\n    "x": %.2f,\n    "y": %.2f,\n    "z": %.2f,\n    "yaw": %.2f\n  }\n}\n',
        tostring(inWorld),
        os.time(),
        x, y, z, yaw
    )

    WriteAtomicJson(json)
    return false -- false = Schleife weiterlaufen lassen
end)
