from app import db


class Session(db.Model):
    __tablename__ = "sessions"

    id = db.Column(db.Integer, primary_key=True)
    filename = db.Column(db.String, unique=True, nullable=False)
    started_at = db.Column(db.DateTime, nullable=False)
    completed_at = db.Column(db.DateTime)
    formulae_upgraded = db.Column(db.Integer, default=0)
    casks_upgraded = db.Column(db.Integer, default=0)
    errors = db.Column(db.Integer, default=0)
    created_at = db.Column(db.DateTime)

    upgrades = db.relationship("Upgrade", backref="session", lazy="dynamic")

    def to_dict(self, include_upgrades=False):
        data = {
            "id": self.id,
            "filename": self.filename,
            "started_at": self.started_at.isoformat() if self.started_at else None,
            "completed_at": self.completed_at.isoformat() if self.completed_at else None,
            "formulae_upgraded": self.formulae_upgraded,
            "casks_upgraded": self.casks_upgraded,
            "errors": self.errors,
            "total_upgraded": self.formulae_upgraded + self.casks_upgraded,
        }
        if include_upgrades:
            data["upgrades"] = [u.to_dict() for u in self.upgrades]
        return data


class Upgrade(db.Model):
    __tablename__ = "upgrades"

    id = db.Column(db.Integer, primary_key=True)
    session_id = db.Column(db.Integer, db.ForeignKey("sessions.id"), nullable=False)
    package_name = db.Column(db.String, nullable=False)
    package_type = db.Column(db.String, nullable=False)
    old_version = db.Column(db.String, nullable=False)
    new_version = db.Column(db.String, nullable=False)

    def to_dict(self):
        return {
            "id": self.id,
            "package_name": self.package_name,
            "package_type": self.package_type,
            "old_version": self.old_version,
            "new_version": self.new_version,
        }
