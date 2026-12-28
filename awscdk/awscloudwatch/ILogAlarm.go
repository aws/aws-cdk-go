package awscloudwatch

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
	"github.com/aws/constructs-go/constructs/v10"
)

// A CloudWatch log alarm.
//
// Exists so `fromLogAlarmArn`/`fromLogAlarmName`
// can return a log-alarm-specific type; optional members can be added later without
// a breaking change (adding to an interface is additive).
type ILogAlarm interface {
	IAlarm
	interfacesawscloudwatch.ILogAlarmRef
}

// The jsii proxy for ILogAlarm
type jsiiProxy_ILogAlarm struct {
	jsiiProxy_IAlarm
	internal.Type__interfacesawscloudwatchILogAlarmRef
}

func (i *jsiiProxy_ILogAlarm) ApplyRemovalPolicy(policy awscdk.RemovalPolicy) {
	if err := i.validateApplyRemovalPolicyParameters(policy); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"applyRemovalPolicy",
		[]interface{}{policy},
	)
}

func (i *jsiiProxy_ILogAlarm) RenderAlarmRule() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"renderAlarmRule",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_ILogAlarm) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_ILogAlarm) AlarmArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"alarmArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ILogAlarm) AlarmName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"alarmName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ILogAlarm) AlarmRef() *interfacesawscloudwatch.AlarmReference {
	var returns *interfacesawscloudwatch.AlarmReference
	_jsii_.Get(
		j,
		"alarmRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ILogAlarm) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ILogAlarm) LogAlarmRef() *interfacesawscloudwatch.LogAlarmReference {
	var returns *interfacesawscloudwatch.LogAlarmReference
	_jsii_.Get(
		j,
		"logAlarmRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ILogAlarm) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ILogAlarm) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

