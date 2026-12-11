package interfacesawsodb

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsodb/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Indicates that this resource can be referenced as a AutonomousDatabaseBackup.
type IAutonomousDatabaseBackupRef interface {
	constructs.IConstruct
	interfaces.IEnvironmentAware
	// A reference to a AutonomousDatabaseBackup resource.
	AutonomousDatabaseBackupRef() *AutonomousDatabaseBackupReference
}

// The jsii proxy for IAutonomousDatabaseBackupRef
type jsiiProxy_IAutonomousDatabaseBackupRef struct {
	internal.Type__constructsIConstruct
	internal.Type__interfacesIEnvironmentAware
}

func (i *jsiiProxy_IAutonomousDatabaseBackupRef) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		i,
		"with",
		args,
		&returns,
	)

	return returns
}

func (j *jsiiProxy_IAutonomousDatabaseBackupRef) AutonomousDatabaseBackupRef() *AutonomousDatabaseBackupReference {
	var returns *AutonomousDatabaseBackupReference
	_jsii_.Get(
		j,
		"autonomousDatabaseBackupRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAutonomousDatabaseBackupRef) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAutonomousDatabaseBackupRef) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

