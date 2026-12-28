package previewawsroute53resolverevents

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/awsevents"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsroute53resolver"
)

// EventBridge event patterns for FirewallDomainList.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as route53resolver_events } from '@aws-cdk/mixins-preview/aws-route53resolver';
//   import { aws_route53resolver as interfaces_route53resolver } from 'aws-cdk-lib/interfaces';
//
//   declare const firewallDomainListRef: interfaces_route53resolver.IFirewallDomainListRef;
//   const firewallDomainListEvents = route53resolver_events.FirewallDomainListEvents.fromFirewallDomainList(firewallDomainListRef);
//
// Experimental.
type FirewallDomainListEvents interface {
	// EventBridge event pattern for FirewallDomainList DNS Firewall Alert.
	// Experimental.
	DnsFirewallAlertPattern(options *DNSFirewallAlert_DNSFirewallAlertProps) *awsevents.EventPattern
	// EventBridge event pattern for FirewallDomainList DNS Firewall Block.
	// Experimental.
	DnsFirewallBlockPattern(options *DNSFirewallBlock_DNSFirewallBlockProps) *awsevents.EventPattern
}

// The jsii proxy struct for FirewallDomainListEvents
type jsiiProxy_FirewallDomainListEvents struct {
	_ byte // padding
}

// Create FirewallDomainListEvents from a FirewallDomainList reference.
// Experimental.
func FirewallDomainListEvents_FromFirewallDomainList(firewallDomainListRef interfacesawsroute53resolver.IFirewallDomainListRef) FirewallDomainListEvents {
	_init_.Initialize()

	if err := validateFirewallDomainListEvents_FromFirewallDomainListParameters(firewallDomainListRef); err != nil {
		panic(err)
	}
	var returns FirewallDomainListEvents

	_jsii_.StaticInvoke(
		"@aws-cdk/mixins-preview.aws_route53resolver.events.FirewallDomainListEvents",
		"fromFirewallDomainList",
		[]interface{}{firewallDomainListRef},
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FirewallDomainListEvents) DnsFirewallAlertPattern(options *DNSFirewallAlert_DNSFirewallAlertProps) *awsevents.EventPattern {
	if err := f.validateDnsFirewallAlertPatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.Invoke(
		f,
		"dnsFirewallAlertPattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FirewallDomainListEvents) DnsFirewallBlockPattern(options *DNSFirewallBlock_DNSFirewallBlockProps) *awsevents.EventPattern {
	if err := f.validateDnsFirewallBlockPatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.Invoke(
		f,
		"dnsFirewallBlockPattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

