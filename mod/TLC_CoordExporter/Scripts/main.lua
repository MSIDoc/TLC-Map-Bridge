local localAppData = os.getenv("LOCALAPPDATA")
local outputDir = localAppData .. "\\TLC_MapBridge"
local tmpFile = outputDir .. "\\live_coords.tmp"
local targetFile = outputDir .. "\\live_coords.json"
local scanTriggerFile = outputDir .. "\\scan_now.txt"

os.execute('mkdir "' .. outputDir .. '" >nul 2>&1')
print("[TLC_CoordExporter] Gestartet (schlanker Modus). Ziel: " .. targetFile .. "\n")

local function WriteAtomicFile(tmpPath, finalPath, contentStr)
    local file = io.open(tmpPath, "w")
    if not file then return false end
    file:write(contentStr)
    file:close()
    os.remove(finalPath)
    os.rename(tmpPath, finalPath)
    return true
end

-- Live-Koordinaten Schleife (alle 500 ms)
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

    WriteAtomicFile(tmpFile, targetFile, json)
    return false
end)

-- On-Demand Dev-Scanner Trigger (lädt poi_scanner.lua nur bei Bedarf!)
LoopAsync(2000, function()
    local trigger = io.open(scanTriggerFile, "r")
    if trigger then
        trigger:close()
        os.remove(scanTriggerFile)
        local ok, scanner = pcall(require, "poi_scanner")
        if ok and scanner and scanner.Run then
            scanner.Run(outputDir, WriteAtomicFile)
        else
            print("[TLC_CoordExporter] Konnte poi_scanner.lua nicht laden: " .. tostring(scanner) .. "\n")
        end
    end
    return false
end)
