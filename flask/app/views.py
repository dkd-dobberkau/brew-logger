from flask import Blueprint, render_template
from sqlalchemy import func

from app import db
from app.models import Session, Upgrade

views_bp = Blueprint("views", __name__)


@views_bp.route("/")
def index():
    """Main dashboard page."""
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
        Session.query.order_by(Session.started_at.desc()).limit(20).all()
    )

    return render_template(
        "index.html",
        total_sessions=total_sessions,
        total_upgrades=total_upgrades,
        most_updated=most_updated,
        recent_sessions=recent_sessions,
    )


@views_bp.route("/sessions/<int:session_id>")
def session_detail(session_id):
    """Session detail fragment for HTMX."""
    session = Session.query.get_or_404(session_id)
    upgrades = session.upgrades.order_by(Upgrade.package_type, Upgrade.package_name).all()
    return render_template("_session_detail.html", session=session, upgrades=upgrades)


@views_bp.route("/packages")
def packages():
    """Packages list page."""
    packages = (
        db.session.query(
            Upgrade.package_name,
            Upgrade.package_type,
            func.count(Upgrade.id).label("upgrade_count"),
            func.max(Session.started_at).label("last_upgraded"),
        )
        .join(Session)
        .group_by(Upgrade.package_name, Upgrade.package_type)
        .order_by(func.count(Upgrade.id).desc())
        .all()
    )
    return render_template("packages.html", packages=packages)


@views_bp.route("/packages/<name>")
def package_detail(name):
    """Package version history."""
    upgrades = (
        db.session.query(Upgrade, Session)
        .join(Session)
        .filter(Upgrade.package_name == name)
        .order_by(Session.started_at.desc())
        .all()
    )
    return render_template("package_detail.html", package_name=name, upgrades=upgrades)
