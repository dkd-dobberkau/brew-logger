from datetime import datetime
from flask import Blueprint, jsonify, request
from sqlalchemy import func

from app import db
from app.models import Session, Upgrade

api_bp = Blueprint("api", __name__)


@api_bp.route("/sessions")
def list_sessions():
    """List all update sessions with pagination and date filtering."""
    limit = request.args.get("limit", 20, type=int)
    offset = request.args.get("offset", 0, type=int)
    from_date = request.args.get("from")
    to_date = request.args.get("to")

    query = Session.query.order_by(Session.started_at.desc())

    if from_date:
        query = query.filter(Session.started_at >= datetime.fromisoformat(from_date))
    if to_date:
        query = query.filter(Session.started_at <= datetime.fromisoformat(to_date))

    total = query.count()
    sessions = query.offset(offset).limit(limit).all()

    return jsonify({
        "total": total,
        "limit": limit,
        "offset": offset,
        "sessions": [s.to_dict() for s in sessions],
    })


@api_bp.route("/sessions/<int:session_id>")
def get_session(session_id):
    """Get a single session with all its package upgrades."""
    session = Session.query.get_or_404(session_id)
    return jsonify(session.to_dict(include_upgrades=True))


@api_bp.route("/packages")
def list_packages():
    """List all unique packages with upgrade statistics."""
    package_type = request.args.get("type")

    query = db.session.query(
        Upgrade.package_name,
        Upgrade.package_type,
        func.count(Upgrade.id).label("upgrade_count"),
        func.max(Session.started_at).label("last_upgraded"),
    ).join(Session).group_by(Upgrade.package_name, Upgrade.package_type)

    if package_type:
        query = query.filter(Upgrade.package_type == package_type)

    query = query.order_by(func.count(Upgrade.id).desc())
    results = query.all()

    return jsonify({
        "packages": [
            {
                "package_name": r.package_name,
                "package_type": r.package_type,
                "upgrade_count": r.upgrade_count,
                "last_upgraded": r.last_upgraded.isoformat() if r.last_upgraded else None,
            }
            for r in results
        ]
    })


@api_bp.route("/packages/<name>/history")
def package_history(name):
    """Get version history for a specific package."""
    upgrades = (
        db.session.query(Upgrade, Session)
        .join(Session)
        .filter(Upgrade.package_name == name)
        .order_by(Session.started_at.desc())
        .all()
    )

    return jsonify({
        "package_name": name,
        "history": [
            {
                "session_id": u.session_id,
                "date": s.started_at.isoformat() if s.started_at else None,
                "old_version": u.old_version,
                "new_version": u.new_version,
            }
            for u, s in upgrades
        ],
    })


@api_bp.route("/stats")
def stats():
    """Get summary statistics."""
    total_sessions = Session.query.count()
    total_upgrades = Upgrade.query.count()

    # Most updated packages
    most_updated = (
        db.session.query(
            Upgrade.package_name,
            Upgrade.package_type,
            func.count(Upgrade.id).label("count"),
        )
        .group_by(Upgrade.package_name, Upgrade.package_type)
        .order_by(func.count(Upgrade.id).desc())
        .limit(10)
        .all()
    )

    # Recent sessions
    recent_sessions = (
        Session.query.order_by(Session.started_at.desc()).limit(5).all()
    )

    return jsonify({
        "total_sessions": total_sessions,
        "total_upgrades": total_upgrades,
        "most_updated_packages": [
            {"package_name": p.package_name, "package_type": p.package_type, "count": p.count}
            for p in most_updated
        ],
        "recent_sessions": [s.to_dict() for s in recent_sessions],
    })
