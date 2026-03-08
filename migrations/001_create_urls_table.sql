CREATE TABLE urls(
    ID BIGSERIAL NOT NULL PRIMARY KEY,
    Short_Code TEXT  NOT NULL UNIQUE,
    Original_URL TEXT  NOT NULL ,
    Created_At TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    Expires_At TIMESTAMP WITH TIME ZONE DEFAULT ,
    Is_Active BOOLEAN NOT NULL DEFAULT true
);

SELECT Original_URL
FROM urls
WHERE Short_Code = $1
    AND Is_Active = true
    AND (Expires_At IS NULL OR Expires_At > now()
);

