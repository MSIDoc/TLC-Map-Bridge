local M = {}

-- Nur auf true setzen, wenn du bewusst eine Text-Debugdatei (poi_scan_dump_X.txt) brauchst
local WRITE_DEBUG_DUMP = false

local function safeGetText(tb)
    if not tb then return "" end
    local res = ""
    pcall(function()
        if tb:IsValid() and tb.GetText then
            res = tb:GetText():ToString()
        end
    end)
    return res
end

local function escapeJson(s)
    s = tostring(s or "")
    s = string.gsub(s, '\\', '\\\\')
    s = string.gsub(s, '"', '\\"')
    s = string.gsub(s, '\n', ' ')
    s = string.gsub(s, '\r', '')
    return s
end

local function makeSlug(name, index)
    local clean = string.lower(tostring(name or ""))
    clean = string.gsub(clean, "ä", "ae")
    clean = string.gsub(clean, "ö", "oe")
    clean = string.gsub(clean, "ü", "ue")
    clean = string.gsub(clean, "ß", "ss")
    clean = string.gsub(clean, "[^a-z0-9]+", "_")
    clean = string.gsub(clean, "^_+", "")
    clean = string.gsub(clean, "_+$", "")
    if clean == "" or clean == "unbekannt" then
        return "poi_" .. tostring(index)
    end
    return clean
end

local function classifyCategory(name)
    local low = string.lower(tostring(name or ""))
    if string.find(low, "dock", 1, true) then return "dock" end
    if string.find(low, "knotenpunkt", 1, true) or string.find(low, "nek", 1, true) then return "relay" end
    if string.find(low, "leuchtfeuer", 1, true) then return "beacon" end
    if string.find(low, "lebensraum", 1, true) then return "habitat" end
    if string.find(low, "siedlung", 1, true) then return "settlement" end
    if string.find(low, "lagerhaus", 1, true) or string.find(low, "saatlager", 1, true) or string.find(low, "reservat", 1, true) then return "storage" end
    if string.find(low, "station", 1, true) or string.find(low, "komplex", 1, true) or string.find(low, "plattform", 1, true) or string.find(low, "turm", 1, true) or string.find(low, "bohrinsel", 1, true) then return "facility" end
    if string.find(low, "boot", 1, true) then return "vehicle" end
    if string.find(low, "rgs-", 1, true) or string.find(low, "sgs-", 1, true) then return "buoy" end
    return "landmark"
end

local function getNextDumpFile(outputDir)
    local idx = 1
    while true do
        local candidate = outputDir .. "\\poi_scan_dump_" .. tostring(idx) .. ".txt"
        local test = io.open(candidate, "r")
        if test then
            test:close()
            idx = idx + 1
        else
            return candidate, idx
        end
    end
end

function M.Run(outputDir, writeAtomicFn)
    local poisTmpFile = outputDir .. "\\pois.tmp"
    local poisTargetFile = outputDir .. "\\pois.json"

    print("[TLC_POIScanner] Aktualisiere Welt-POIs...\n")

    local locWidgets = FindAllOf("BP_LocatorWidget_Simple_Large_C")
    local lines = {}
    local pois = {}
    local seenCoords = {}

    if locWidgets then
        for i, lw in ipairs(locWidgets) do
            if lw and lw:IsValid() then
                local nameTxt = safeGetText(lw.LocatorNameTB)
                nameTxt = string.gsub(nameTxt, "^%s+", "")
                nameTxt = string.gsub(nameTxt, "%s+$", "")

                local wx, wy = 0.0, 0.0
                local gotWorldLoc = pcall(function()
                    local loc = lw:GetWorldLocation()
                    if loc then
                        wx = loc.X or 0.0
                        wy = loc.Y or 0.0
                    end
                end)

                if gotWorldLoc and (wx ~= 0.0 or wy ~= 0.0) then
                    local mapX = wx / 10000.0
                    local mapY = wy / 10000.0
                    local coordKey = string.format("%.2f_%.2f", mapX, mapY)

                    if WRITE_DEBUG_DUMP then
                        table.insert(lines, string.format("[%03d] Map=(%.2f, %.2f) | Name='%s'", i, mapX, mapY, nameTxt))
                    end

                    if not seenCoords[coordKey] and nameTxt ~= "" and nameTxt ~= "Unbekannt" and nameTxt ~= "Boot" then
                        seenCoords[coordKey] = true
                        table.insert(pois, {
                            id = makeSlug(nameTxt, #pois + 1),
                            name = nameTxt,
                            category = classifyCategory(nameTxt),
                            x = mapX,
                            y = mapY
                        })
                    end
                end
            end
        end
    end

    table.sort(pois, function(a, b) return a.name < b.name end)

    local usedIds = {}
    for _, p in ipairs(pois) do
        if usedIds[p.id] then
            usedIds[p.id] = usedIds[p.id] + 1
            p.id = p.id .. "_" .. tostring(usedIds[p.id])
        else
            usedIds[p.id] = 1
        end
    end

    local jsonLines = {}
    table.insert(jsonLines, '{')
    table.insert(jsonLines, '  "version": 1,')
    table.insert(jsonLines, '  "generatedAt": "' .. os.date("%Y-%m-%dT%H:%M:%S") .. '",')
    table.insert(jsonLines, '  "pois": [')
    for idx, p in ipairs(pois) do
        local comma = (idx < #pois) and "," or ""
        table.insert(jsonLines, string.format(
            '    { "id": "%s", "name": "%s", "category": "%s", "x": %.2f, "y": %.2f }%s',
            escapeJson(p.id), escapeJson(p.name), escapeJson(p.category), p.x, p.y, comma
        ))
    end
    table.insert(jsonLines, '  ]')
    table.insert(jsonLines, '}')

    writeAtomicFn(poisTmpFile, poisTargetFile, table.concat(jsonLines, "\n") .. "\n")

    if WRITE_DEBUG_DUMP then
        local currentDumpFile, scanNum = getNextDumpFile(outputDir)
        table.insert(lines, 1, "=== TLC FULL POI EXPORT #" .. scanNum .. " (" .. os.date("%Y-%m-%d %H:%M:%S") .. ") ===")
        table.insert(lines, "\n=== EXPORTIERT IN pois.json: " .. #pois .. " eindeutige POIs ===")
        local f = io.open(currentDumpFile, "w")
        if f then
            f:write(table.concat(lines, "\n") .. "\n")
            f:close()
        end
    end

    print(string.format("[TLC_POIScanner] Fertig! %d POIs aktualisiert.\n", #pois))
end

return M
