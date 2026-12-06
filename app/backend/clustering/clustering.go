// clustering.go
// Package clustering names the nodes of a multi-process Filterest installation
// and keeps their cutover state: which application process may serve, which
// PostgreSQL node is the primary, and whether each is currently healthy.
//
// It deliberately does NOT route traffic. The edge is Nginx, which balances and
// proxies far better than application code can; this package only decides and
// reports what Nginx and the application have to be told. Whatever an
// off-the-shelf edge or PostgreSQL tool already does belongs there, not here.
//
// The package is intentionally self-contained and does NOT import any other
// easelect package. It is wired up by the caller and must not be connected to
// the running application until a batch explicitly integrates it.
//
// Core components:
//
//	AppNode / DBNode — the installation's nodes, their roles and health.
//	DBPool           — read-replica-aware *sql.DB router over DBNodes.
//	HealthChecker    — periodic prober that updates NodeStatus on all nodes.
//
// Quick-start:
//
//	appNodes := []*clustering.AppNode{
//	    {ID: "app-1", Address: "http://10.0.0.1:8082", DesiredState: clustering.AppDesiredStateActive},
//	    {ID: "app-2", Address: "http://10.0.0.2:8082", DesiredState: clustering.AppDesiredStateStandby},
//	}
//	dbNodes := []*clustering.DBNode{
//	    {ID: "db-primary",   DSN: "host=db1 ...", Role: clustering.DBRolePrimary},
//	    {ID: "db-replica-1", DSN: "host=db2 ...", Role: clustering.DBRoleReplica},
//	}
//
//	pool, _ := clustering.NewDBPool(dbNodes, nil)
//
//	hc := clustering.NewHealthChecker(clustering.HealthCheckerConfig{}, appNodes, dbNodes, nil)
//	hc.Start(ctx)
//
//	// Nginx is then told which nodes answer true to RouteEligible().
package clustering
